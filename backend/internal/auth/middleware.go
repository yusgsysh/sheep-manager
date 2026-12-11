package auth

import (
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	// ContextAdminID is the authenticated administrator id.
	ContextAdminID = "auth.admin_id"
	// ContextSessionID is the session id bound to the access token.
	ContextSessionID = "auth.session_id"
	// ContextClaims holds the parsed access token claims.
	ContextClaims = "auth.claims"
)

// Require validates the Bearer access token on every protected request.
func Require(secret string) gin.HandlerFunc {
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
		c.Set(ContextAdminID, claims.Subject)
		c.Set(ContextSessionID, claims.SessionID)
		c.Set(ContextClaims, claims)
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
