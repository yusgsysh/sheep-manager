package auth

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/adminuser"
	"github.com/yusgsysh/sheep-manager/backend/ent/authsession"
)

const (
	// ContextAdminID is the authenticated administrator id.
	ContextAdminID = "auth.admin_id"
	// ContextSessionID is the session id bound to the access token.
	ContextSessionID = "auth.session_id"
	// ContextClaims holds the parsed access token claims.
	ContextClaims = "auth.claims"
)

// Require validates the Bearer access token and its backing session on every
// protected request. Checking the session makes logout and device revocation
// effective immediately instead of waiting for the JWT to expire.
func Require(secret string, client *ent.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		const prefix = "Bearer "
		if !strings.HasPrefix(header, prefix) {
			c.AbortWithStatusJSON(401, gin.H{"error": gin.H{"code": "unauthorized", "message": "缺少访问令牌"}})
			return
		}
		claims, err := ParseAccessToken(secret, strings.TrimSpace(strings.TrimPrefix(header, prefix)))
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": gin.H{"code": "unauthorized", "message": "访问令牌无效或已过期"}})
			return
		}
		adminID, err := uuid.Parse(claims.Subject)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": gin.H{"code": "unauthorized", "message": "访问令牌无效或已过期"}})
			return
		}
		sessionID, err := uuid.Parse(claims.SessionID)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": gin.H{"code": "unauthorized", "message": "访问令牌无效或已过期"}})
			return
		}
		active, err := client.AuthSession.Query().Where(
			authsession.ID(sessionID),
			authsession.RevokedAtIsNil(),
			authsession.ExpiresAtGT(time.Now().UTC()),
			authsession.HasOwnerWith(adminuser.ID(adminID)),
		).Exist(c.Request.Context())
		if err != nil || !active {
			c.AbortWithStatusJSON(401, gin.H{"error": gin.H{"code": "unauthorized", "message": "登录状态已失效"}})
			return
		}
		c.Set(ContextAdminID, claims.Subject)
		c.Set(ContextSessionID, claims.SessionID)
		c.Set(ContextClaims, claims)
		c.Next()
	}
}

// RequireOffline authenticates every protected request as the local offline
// administrator. It is only mounted when config.ValidateOffline accepted the
// loopback-only mobile offline configuration.
func RequireOffline(adminID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(ContextAdminID, adminID)
		c.Next()
	}
}

// AdminID returns the authenticated administrator id.
func AdminID(c *gin.Context) string {
	value, _ := c.Get(ContextAdminID)
	id, _ := value.(string)
	return id
}

// SessionID returns the session id bound to the current access token.
func SessionID(c *gin.Context) string {
	value, _ := c.Get(ContextSessionID)
	id, _ := value.(string)
	return id
}
