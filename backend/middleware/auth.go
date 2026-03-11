package middleware

import (
	"bookstore/models"
	"bookstore/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	UserKey  = "user"
	TokenKey = "token"
)

func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "authorization header required"})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid authorization header"})
			return
		}

		user, err := utils.ExtractUserFromToken(parts[1], jwtSecret)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid or expired token"})
			return
		}

		c.Set(UserKey, user)
		c.Set(TokenKey, parts[1])
		c.Set("userID", user.ID)
		c.Set("username", user.Username)
		c.Set("userRole", string(user.Role))
		c.Next()
	}
}

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get(UserKey)
		if !exists || user == nil {
			utils.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}
		c.Next()
	}
}

func RequireRole(roles ...models.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get(UserKey)
		if !exists || user == nil {
			utils.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}

		u := user.(*models.User)
		hasRole := false
		for _, role := range roles {
			if u.Role == role {
				hasRole = true
				break
			}
		}

		if !hasRole {
			utils.Forbidden(c, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

func GetUser(c *gin.Context) *models.User {
	if user, exists := c.Get(UserKey); exists {
		return user.(*models.User)
	}
	return nil
}

func GetToken(c *gin.Context) string {
	if token, exists := c.Get(TokenKey); exists {
		return token.(string)
	}
	return ""
}
