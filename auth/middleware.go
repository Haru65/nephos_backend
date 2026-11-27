package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const claimsContextKey = "auth_claims"

func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "bearer token required"})
			return
		}
		claims, err := ParseToken(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}
		c.Set(claimsContextKey, claims)
		c.Next()
	}
}

func UserID(c *gin.Context) string {
	claims, _ := c.Get(claimsContextKey)
	if typed, ok := claims.(*Claims); ok {
		return typed.UserID
	}
	return ""
}

func OrganizationID(c *gin.Context) string {
	claims, _ := c.Get(claimsContextKey)
	if typed, ok := claims.(*Claims); ok {
		return typed.OrganizationID
	}
	return ""
}
