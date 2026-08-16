package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/example/event-registration-api/internal/pkg/auth"
	"github.com/example/event-registration-api/internal/pkg/response"
)

type UserContext struct {
	ID       int64
	Username string
	Role     string
}

const userContextKey = "current_user"

func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			response.Error(c, http.StatusUnauthorized, "missing bearer token")
			return
		}

		tokenString := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		claims, err := auth.ParseToken(tokenString, secret)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		c.Set(userContextKey, UserContext{
			ID:       claims.UserID(),
			Username: claims.Username,
			Role:     claims.Role,
		})
		c.Next()
	}
}

func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, role := range roles {
		allowed[role] = true
	}

	return func(c *gin.Context) {
		user := CurrentUser(c)
		if user == nil || !allowed[user.Role] {
			response.Error(c, http.StatusForbidden, "forbidden")
			return
		}
		c.Next()
	}
}

func CurrentUser(c *gin.Context) *UserContext {
	value, exists := c.Get(userContextKey)
	if !exists {
		return nil
	}
	user, ok := value.(UserContext)
	if !ok {
		return nil
	}
	return &user
}
