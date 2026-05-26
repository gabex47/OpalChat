package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	userIDKey    = "opalchat.user_id"
	sessionIDKey = "opalchat.session_id"
)

func (s *Service) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		rawToken := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		claims, err := s.AuthenticateToken(c.Request.Context(), rawToken)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		c.Set(userIDKey, claims.Subject)
		c.Set(sessionIDKey, claims.ID)
		c.Next()
	}
}

func UserID(c *gin.Context) string {
	value, _ := c.Get(userIDKey)
	userID, _ := value.(string)
	return userID
}

func SessionID(c *gin.Context) string {
	value, _ := c.Get(sessionIDKey)
	sessionID, _ := value.(string)
	return sessionID
}
