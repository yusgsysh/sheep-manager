package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	// RefreshCookieName is the HttpOnly cookie carrying the rotating refresh token.
	RefreshCookieName = "sm_refresh"
	// RefreshCookiePath limits the cookie to the auth endpoints.
	RefreshCookiePath = "/api/v1/auth"

	accessTokenType  = "access"
	tokenIssuer      = "sheep-manager"
	bcryptCost       = 12
	refreshTokenSize = 32
)

// Claims is the JWT payload for short-lived access tokens.
type Claims struct {
	SessionID string `json:"sid"`
	TokenType string `json:"typ"`
	jwt.RegisteredClaims
}

// HashPassword derives a bcrypt hash for storage.
func HashPassword(password string) (string, error) {
	if len(password) < 8 {
		return "", errors.New("password must be at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword compares a plain password with a stored bcrypt hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// NewRefreshToken generates "sessionID.secret" and the hash persisted in the
// database. Only the hash is ever stored server-side.
func NewRefreshToken(sessionID string) (raw, hash string, err error) {
	secret := make([]byte, refreshTokenSize)
	if _, err := rand.Read(secret); err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}
	raw = sessionID + "." + base64.RawURLEncoding.EncodeToString(secret)
	return raw, HashRefreshToken(raw), nil
}

// HashRefreshToken hashes a complete refresh token for storage/lookup.
func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// ParseRefreshToken extracts the session id from a refresh token.
func ParseRefreshToken(raw string) (string, bool) {
	parts := strings.SplitN(strings.TrimSpace(raw), ".", 2)
	if len(parts) != 2 || parts[1] == "" {
		return "", false
	}
	if _, err := uuid.Parse(parts[0]); err != nil {
		return "", false
	}
	return parts[0], true
}

// IssueAccessToken signs a short-lived JWT bound to one session.
func IssueAccessToken(secret, adminID, sessionID string, ttl time.Duration, now time.Time) (string, error) {
	claims := Claims{
		SessionID: sessionID,
		TokenType: accessTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   adminID,
			Issuer:    tokenIssuer,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now.Add(-time.Minute)),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// ParseAccessToken validates the signature, issuer and token type.
func ParseAccessToken(secret, raw string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method %s", t.Method.Alg())
		}
		return []byte(secret), nil
	}, jwt.WithIssuer(tokenIssuer), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	if !token.Valid || claims.TokenType != accessTokenType || claims.SessionID == "" || claims.Subject == "" {
		return nil, errors.New("invalid access token")
	}
	return claims, nil
}
