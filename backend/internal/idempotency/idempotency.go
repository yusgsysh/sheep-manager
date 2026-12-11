// Package idempotency implements the Idempotency-Key protocol for mutating API
// requests.
//
// A client sends a unique key as the Idempotency-Key header with a write. The
// first request executes normally and its successful response is stored. A
// retry with the same key and the same request replays that response instead of
// running the handler again, which protects against duplicate clicks and
// responses lost to network jitter. Reusing a key for a different request is
// rejected, and a retry that arrives while the first one is still running gets
// a 409 so the client can try again shortly.
package idempotency

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/internal/auth"
	"github.com/yusgsysh/sheep-manager/backend/internal/httpx"
)

const (
	// Header carries the client-generated idempotency key.
	Header = "Idempotency-Key"
	// ReplayHeader marks a response that was replayed from a previous request.
	ReplayHeader = "Idempotent-Replayed"

	maxKeyLength     = 200
	maxRequestBytes  = 32 << 20
	maxResponseBytes = 1 << 20
	completedTTL     = 24 * time.Hour
	inFlightTTL      = 2 * time.Minute
)

var mutatingMethods = map[string]bool{
	http.MethodPost:   true,
	http.MethodPut:    true,
	http.MethodPatch:  true,
	http.MethodDelete: true,
}

// Store persists idempotency keys and their responses.
type Store struct {
	db  *sql.DB
	now func() time.Time
}

// New builds a store backed by the SQLite database.
func New(db *sql.DB) *Store {
	return &Store{db: db, now: time.Now}
}

// Middleware returns the Gin middleware that enforces idempotency for requests
// that carry an Idempotency-Key header.
func (s *Store) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !mutatingMethods[c.Request.Method] {
			c.Next()
			return
		}
		key := strings.TrimSpace(c.GetHeader(Header))
		if key == "" {
			c.Next()
			return
		}
		if len(key) > maxKeyLength {
			httpx.Error(c, http.StatusBadRequest, "invalid_idempotency_key", "幂等键过长")
			return
		}
		adminID := auth.AdminID(c)
		if adminID == "" {
			httpx.Error(c, http.StatusUnauthorized, "unauthorized", "缺少访问令牌")
			return
		}

		body, err := io.ReadAll(io.LimitReader(c.Request.Body, maxRequestBytes+1))
		if err != nil {
			httpx.Error(c, http.StatusBadRequest, "bad_request", "无法读取请求内容")
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
		if len(body) > maxRequestBytes {
			httpx.Error(c, http.StatusRequestEntityTooLarge, "payload_too_large", "请求内容过大")
			return
		}

		hash := requestHash(c.Request.Method, c.Request.URL.RequestURI(), c.GetHeader("Content-Type"), body)
		now := s.now().UTC()
		owner := uuid.NewString()
		claimed, replay, err := s.claim(c.Request.Context(), adminID, key, owner, c.Request.Method, c.Request.URL.RequestURI(), hash, now)
		switch {
		case errors.Is(err, errKeyReused):
			httpx.Error(c, http.StatusConflict, "idempotency_key_reused", "该幂等键已用于其他请求，请使用新的幂等键")
			return
		case err != nil:
			slog.Error("claim idempotency key", "key", key, "error", err)
			httpx.Error(c, http.StatusInternalServerError, "idempotency_error", "服务器处理失败")
			return
		}

		if replay != nil {
			c.Header(ReplayHeader, "true")
			if replay.status == http.StatusNoContent {
				c.Status(http.StatusNoContent)
				c.Abort()
				return
			}
			contentType := replay.contentType
			if contentType == "" {
				contentType = "application/json; charset=utf-8"
			}
			c.Data(replay.status, contentType, replay.body)
			c.Abort()
			return
		}
		if !claimed {
			c.Header("Retry-After", "1")
			httpx.Error(c, http.StatusConflict, "idempotency_in_progress", "相同请求正在处理中，请稍后重试")
			return
		}

		recorder := &responseRecorder{ResponseWriter: c.Writer}
		c.Writer = recorder
		// The finish step must survive a client disconnect: storing the response
		// is exactly what lets the next retry avoid a duplicate write. It runs
		// before the buffered response is flushed, so a client only receives a
		// success once the retry can replay it.
		finishCtx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 5*time.Second)
		defer func() {
			c.Writer = recorder.ResponseWriter
			if p := recover(); p != nil {
				if err := s.release(finishCtx, adminID, key, owner); err != nil {
					slog.Error("release idempotency key", "key", key, "error", err)
				}
				cancel()
				panic(p)
			}
			if err := s.finish(finishCtx, adminID, key, owner, recorder); err != nil {
				slog.Error("finish idempotency key", "key", key, "error", err)
				cancel()
				// Never acknowledge a successful business write unless its
				// response is durable for replay. Keep the key in place so a
				// retry cannot immediately execute the same write again.
				httpx.Error(c, http.StatusInternalServerError, "idempotency_error", "无法保存幂等响应，请稍后重试")
				return
			}
			cancel()
			recorder.flush(c.Writer)
		}()
		c.Next()
	}
}

type storedResponse struct {
	requestHash string
	completed   bool
	status      int
	contentType string
	body        []byte
}

// claim tries to take ownership of a key. It returns (true, nil, nil) when the
// request should run, (false, response, nil) when a stored response should be
// replayed, and (false, nil, nil) when another request owns the key.
func (s *Store) claim(ctx context.Context, adminID, key, owner, method, path, hash string, now time.Time) (bool, *storedResponse, error) {
	// Expired keys are useless; drop them opportunistically before claiming.
	if _, err := s.db.ExecContext(ctx,
		`DELETE FROM idempotency_keys WHERE created_at < ?`,
		now.Add(-completedTTL).Unix(),
	); err != nil {
		return false, nil, err
	}

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO idempotency_keys (admin_user_id, key, owner, method, path, request_hash, completed, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, 0, ?)`,
		adminID, key, owner, method, path, hash, now.Unix(),
	)
	if err == nil {
		return true, nil, nil
	}

	existing, found, loadErr := s.load(ctx, adminID, key)
	if loadErr != nil {
		return false, nil, loadErr
	}
	if !found {
		// The conflict was resolved by a concurrent cleanup; retry the insert once.
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO idempotency_keys (admin_user_id, key, owner, method, path, request_hash, completed, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, 0, ?)`,
			adminID, key, owner, method, path, hash, now.Unix(),
		); err != nil {
			return false, nil, err
		}
		return true, nil, nil
	}

	if existing.requestHash != hash {
		return false, nil, errKeyReused
	}
	if existing.completed {
		return false, &existing, nil
	}

	// Only legacy ownerless rows can be taken over. A row with a live owner
	// may have committed its business write before a crash or response-storage
	// failure, so executing it again would risk duplicate data.
	result, err := s.db.ExecContext(ctx,
		`UPDATE idempotency_keys
		    SET owner = ?, method = ?, path = ?, request_hash = ?, created_at = ?
		  WHERE admin_user_id = ? AND key = ? AND owner = '' AND completed = 0 AND created_at < ?`,
		owner, method, path, hash, now.Unix(), adminID, key, now.Add(-inFlightTTL).Unix(),
	)
	if err != nil {
		return false, nil, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, nil, err
	}
	return rows == 1, nil, nil
}

// load returns the stored row, or found=false when the key does not exist.
func (s *Store) load(ctx context.Context, adminID, key string) (storedResponse, bool, error) {
	var (
		out         storedResponse
		completed   sql.NullBool
		response    sql.NullInt64
		contentType sql.NullString
		body        []byte
	)
	err := s.db.QueryRowContext(ctx,
		`SELECT request_hash, completed, response_code, content_type, response_body
		   FROM idempotency_keys
		  WHERE admin_user_id = ? AND key = ?`,
		adminID, key,
	).Scan(&out.requestHash, &completed, &response, &contentType, &body)
	if errors.Is(err, sql.ErrNoRows) {
		return storedResponse{}, false, nil
	}
	if err != nil {
		return storedResponse{}, false, err
	}
	out.completed = completed.Bool
	out.status = int(response.Int64)
	out.contentType = contentType.String
	out.body = body
	return out, true, nil
}

// finish stores a successful response for replay and releases the key after a
// failed one, so the client may retry the same key.
func (s *Store) finish(ctx context.Context, adminID, key, owner string, recorder *responseRecorder) error {
	status := recorder.Status()
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return s.release(ctx, adminID, key, owner)
	}
	if recorder.overflow {
		return errors.New("idempotent response exceeds the replay size limit")
	}
	contentType := recorder.Header().Get("Content-Type")
	result, err := s.db.ExecContext(ctx,
		`UPDATE idempotency_keys
		    SET completed = 1, response_code = ?, content_type = ?, response_body = ?, completed_at = ?
		  WHERE admin_user_id = ? AND key = ? AND owner = ? AND completed = 0`,
		status, contentType, recorder.body.Bytes(), s.now().UTC().Unix(), adminID, key, owner,
	)
	if err != nil {
		return fmt.Errorf("store idempotent response: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check idempotent response write: %w", err)
	}
	if rows != 1 {
		return errors.New("idempotency key ownership changed before response was stored")
	}
	return nil
}

func (s *Store) release(ctx context.Context, adminID, key, owner string) error {
	if _, err := s.db.ExecContext(ctx,
		`DELETE FROM idempotency_keys WHERE admin_user_id = ? AND key = ? AND owner = ? AND completed = 0`,
		adminID, key, owner,
	); err != nil {
		return fmt.Errorf("release idempotency key: %w", err)
	}
	return nil
}

// errKeyReused marks a key that was already used for another request.
var errKeyReused = errors.New("idempotency key reused for a different request")

func requestHash(method, path, contentType string, body []byte) string {
	sum := sha256.New()
	sum.Write([]byte(method))
	sum.Write([]byte{0})
	sum.Write([]byte(path))
	sum.Write([]byte{0})
	// Multipart bodies carry a random boundary, and clients rebuild the whole
	// body on a retry. Hashing the raw bytes would make every retry of the same
	// upload look like a different request and be rejected as a reused key, so
	// multipart requests are fingerprinted part by part instead.
	if mediaType, params, err := mime.ParseMediaType(contentType); err == nil && mediaType == "multipart/form-data" {
		if boundary := params["boundary"]; boundary != "" && hashMultipartParts(sum, boundary, body) {
			return hex.EncodeToString(sum.Sum(nil))
		}
	}
	sum.Write(body)
	return hex.EncodeToString(sum.Sum(nil))
}

// hashMultipartParts writes a boundary-independent fingerprint of the body: each
// part contributes its form name, file name, and a digest of its content. It
// reports false when the body cannot be parsed as multipart, so the caller can
// fall back to hashing the raw bytes.
func hashMultipartParts(sum hash.Hash, boundary string, body []byte) bool {
	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return true
		}
		if err != nil {
			return false
		}
		content := sha256.New()
		_, copyErr := io.Copy(content, part)
		part.Close()
		if copyErr != nil {
			return false
		}
		sum.Write([]byte(part.FormName()))
		sum.Write([]byte{0})
		sum.Write([]byte(part.FileName()))
		sum.Write([]byte{0})
		sum.Write([]byte(hex.EncodeToString(content.Sum(nil))))
		sum.Write([]byte{0})
	}
}

// responseRecorder buffers the handler's response. The bytes are stored for
// replay and flushed to the client only after the idempotency row is
// committed, so a retry never races the first response.
type responseRecorder struct {
	gin.ResponseWriter
	status   int
	body     bytes.Buffer
	overflow bool
}

func (r *responseRecorder) WriteHeader(code int) {
	if r.status == 0 {
		r.status = code
	}
}

func (r *responseRecorder) WriteHeaderNow() {
	if r.status == 0 {
		r.status = http.StatusOK
	}
}

func (r *responseRecorder) Write(data []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	r.body.Write(data)
	if r.body.Len() > maxResponseBytes {
		r.overflow = true
	}
	return len(data), nil
}

func (r *responseRecorder) WriteString(data string) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	r.body.WriteString(data)
	if r.body.Len() > maxResponseBytes {
		r.overflow = true
	}
	return len(data), nil
}

func (r *responseRecorder) Status() int {
	if r.status == 0 {
		return http.StatusOK
	}
	return r.status
}

func (r *responseRecorder) Size() int {
	return r.body.Len()
}

func (r *responseRecorder) Written() bool {
	return r.status != 0
}

// flush writes the buffered response to the real client writer.
func (r *responseRecorder) flush(w gin.ResponseWriter) {
	status := r.Status()
	w.WriteHeader(status)
	if r.body.Len() > 0 {
		_, _ = w.Write(r.body.Bytes())
		return
	}
	w.WriteHeaderNow()
}
