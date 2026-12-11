package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/adminuser"
	"github.com/yusgsysh/sheep-manager/backend/ent/authsession"
	"github.com/yusgsysh/sheep-manager/backend/internal/config"
)

// ErrInvalidCredentials is returned for both unknown users and bad passwords
// so the API does not reveal which one failed.
var ErrInvalidCredentials = errors.New("invalid username or password")

// ErrSessionInvalid is returned when a refresh token cannot be used.
var ErrSessionInvalid = errors.New("session is invalid or expired")

// User is the authenticated administrator as exposed by the API.
type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

// Session is one signed-in device.
type Session struct {
	ID         string     `json:"id"`
	DeviceName string     `json:"device_name,omitempty"`
	UserAgent  string     `json:"user_agent,omitempty"`
	IPAddress  string     `json:"ip_address,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt time.Time  `json:"last_used_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	Current    bool       `json:"current"`
}

// Tokens is the result of a login or refresh.
type Tokens struct {
	AccessToken  string  `json:"access_token"`
	TokenType    string  `json:"token_type"`
	ExpiresIn    int     `json:"expires_in"`
	RefreshToken string  `json:"-"`
	User         User    `json:"user"`
	Session      Session `json:"session"`
}

// Service implements administrator authentication and device sessions.
type Service struct {
	client  *ent.Client
	cfg     config.Config
	limiter *limiter
	now     func() time.Time
}

// NewService builds the authentication service.
func NewService(client *ent.Client, cfg config.Config) *Service {
	return &Service{
		client:  client,
		cfg:     cfg,
		limiter: newLimiter(10, 5*time.Minute),
		now:     time.Now,
	}
}

// EnsureAdmin creates the bootstrap administrator when the table is empty.
func EnsureAdmin(ctx context.Context, client *ent.Client, username, password string) error {
	count, err := client.AdminUser.Query().Count(ctx)
	if err != nil {
		return fmt.Errorf("count administrators: %w", err)
	}
	if count > 0 {
		return nil
	}
	hash, err := HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash bootstrap password: %w", err)
	}
	if _, err := client.AdminUser.Create().
		SetUsername(username).
		SetPasswordHash(hash).
		Save(ctx); err != nil {
		return fmt.Errorf("create bootstrap administrator: %w", err)
	}
	return nil
}

// Login verifies credentials, opens a device session and issues tokens.
func (s *Service) Login(ctx context.Context, username, password, deviceName, userAgent, ip string) (Tokens, error) {
	key := "login:" + ip + ":" + username
	if !s.limiter.allow(key) {
		return Tokens{}, errors.New("too many login attempts, please wait and try again")
	}

	user, err := s.client.AdminUser.Query().
		Where(adminuser.UsernameEQ(username)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return Tokens{}, ErrInvalidCredentials
		}
		return Tokens{}, fmt.Errorf("load administrator: %w", err)
	}
	if !CheckPassword(user.PasswordHash, password) {
		return Tokens{}, ErrInvalidCredentials
	}
	s.limiter.reset(key)

	now := s.now().UTC()
	sessionID := uuid.New()
	raw, hash, err := NewRefreshToken(sessionID.String())
	if err != nil {
		return Tokens{}, err
	}
	session, err := s.client.AuthSession.Create().
		SetID(sessionID).
		SetOwnerID(user.ID).
		SetRefreshTokenHash(hash).
		SetNillableDeviceName(trimmed(deviceName, 120)).
		SetNillableUserAgent(trimmed(userAgent, 512)).
		SetNillableIPAddress(trimmed(ip, 64)).
		SetCreatedAt(now).
		SetLastUsedAt(now).
		SetExpiresAt(now.Add(s.cfg.RefreshTokenTTL)).
		Save(ctx)
	if err != nil {
		return Tokens{}, fmt.Errorf("create session: %w", err)
	}
	return s.assemble(user, session, raw, now), nil
}

// Refresh rotates a refresh token and returns new tokens.
func (s *Service) Refresh(ctx context.Context, raw string) (Tokens, error) {
	sessionID, ok := ParseRefreshToken(raw)
	if !ok {
		return Tokens{}, ErrSessionInvalid
	}
	id, err := uuid.Parse(sessionID)
	if err != nil {
		return Tokens{}, ErrSessionInvalid
	}
	session, err := s.client.AuthSession.Query().
		Where(authsession.ID(id)).
		WithOwner().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return Tokens{}, ErrSessionInvalid
		}
		return Tokens{}, fmt.Errorf("load session: %w", err)
	}
	now := s.now().UTC()
	if !session.RevokedAt.IsZero() || !session.ExpiresAt.After(now) {
		return Tokens{}, ErrSessionInvalid
	}
	stored := session.RefreshTokenHash
	provided := HashRefreshToken(raw)
	if subtle.ConstantTimeCompare([]byte(stored), []byte(provided)) != 1 {
		// A previously rotated token was replayed: revoke the device session.
		_, _ = s.client.AuthSession.UpdateOneID(session.ID).SetRevokedAt(now).Save(ctx)
		return Tokens{}, ErrSessionInvalid
	}
	owner, err := session.Edges.OwnerOrErr()
	if err != nil {
		return Tokens{}, fmt.Errorf("load session owner: %w", err)
	}

	newRaw, newHash, err := NewRefreshToken(sessionID)
	if err != nil {
		return Tokens{}, err
	}
	updated, err := s.client.AuthSession.UpdateOneID(session.ID).
		SetRefreshTokenHash(newHash).
		SetLastUsedAt(now).
		SetExpiresAt(now.Add(s.cfg.RefreshTokenTTL)).
		Save(ctx)
	if err != nil {
		return Tokens{}, fmt.Errorf("rotate session: %w", err)
	}
	return s.assemble(owner, updated, newRaw, now), nil
}

// Logout revokes the device session carried by the refresh token.
func (s *Service) Logout(ctx context.Context, raw string) error {
	sessionID, ok := ParseRefreshToken(raw)
	if !ok {
		return nil
	}
	id, err := uuid.Parse(sessionID)
	if err != nil {
		return nil
	}
	now := s.now().UTC()
	_, err = s.client.AuthSession.Update().
		Where(authsession.ID(id), authsession.RevokedAtIsNil()).
		SetRevokedAt(now).
		Save(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}

// Sessions lists the administrator's devices, newest first.
func (s *Service) Sessions(ctx context.Context, adminID, currentSessionID string) ([]Session, error) {
	adminUUID, err := uuid.Parse(adminID)
	if err != nil {
		return nil, ErrSessionInvalid
	}
	rows, err := s.client.AuthSession.Query().
		Where(authsession.HasOwnerWith(adminuser.ID(adminUUID))).
		Order(ent.Desc(authsession.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	out := make([]Session, 0, len(rows))
	for _, row := range rows {
		out = append(out, toSession(row, row.ID.String() == currentSessionID))
	}
	return out, nil
}

// RevokeSession signs out one of the administrator's devices.
func (s *Service) RevokeSession(ctx context.Context, adminID, sessionID string) error {
	adminUUID, err := uuid.Parse(adminID)
	if err != nil {
		return ErrSessionInvalid
	}
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return &ent.NotFoundError{}
	}
	now := s.now().UTC()
	n, err := s.client.AuthSession.Update().
		Where(authsession.ID(sessionUUID), authsession.HasOwnerWith(adminuser.ID(adminUUID)), authsession.RevokedAtIsNil()).
		SetRevokedAt(now).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	if n == 0 {
		return &ent.NotFoundError{}
	}
	return nil
}

// Me loads the administrator profile.
func (s *Service) Me(ctx context.Context, adminID string) (User, error) {
	id, err := uuid.Parse(adminID)
	if err != nil {
		return User{}, ErrSessionInvalid
	}
	user, err := s.client.AdminUser.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return User{}, ErrSessionInvalid
		}
		return User{}, fmt.Errorf("load administrator: %w", err)
	}
	return toUser(user), nil
}

func (s *Service) assemble(user *ent.AdminUser, session *ent.AuthSession, rawRefresh string, now time.Time) Tokens {
	access, _ := IssueAccessToken(s.cfg.TokenSecret, user.ID.String(), session.ID.String(), s.cfg.AccessTokenTTL, now)
	return Tokens{
		AccessToken:  access,
		TokenType:    "Bearer",
		ExpiresIn:    int(s.cfg.AccessTokenTTL.Seconds()),
		RefreshToken: rawRefresh,
		User:         toUser(user),
		Session:      toSession(session, true),
	}
}

func toUser(user *ent.AdminUser) User {
	return User{ID: user.ID.String(), Username: user.Username, CreatedAt: user.CreatedAt.UTC()}
}

func toSession(session *ent.AuthSession, current bool) Session {
	out := Session{
		ID:         session.ID.String(),
		DeviceName: session.DeviceName,
		UserAgent:  session.UserAgent,
		IPAddress:  session.IPAddress,
		CreatedAt:  session.CreatedAt.UTC(),
		LastUsedAt: session.LastUsedAt.UTC(),
		ExpiresAt:  session.ExpiresAt.UTC(),
		Current:    current,
	}
	if !session.RevokedAt.IsZero() {
		t := session.RevokedAt.UTC()
		out.RevokedAt = &t
	}
	return out
}

func trimmed(value string, max int) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if len(value) > max {
		value = value[:max]
	}
	return &value
}
