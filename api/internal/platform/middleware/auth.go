package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"user-dashboard/api/internal/platform/apiresponse"
	"user-dashboard/api/internal/platform/util"
)

const ContextUserIDKey = "userID"
const ContextUserEmailKey = "userEmail"
const ContextUserRoleKey = "userRole"

func JWTAuth(jwtManager *util.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			apiresponse.Error(c, http.StatusUnauthorized, apiresponse.CodeUnauthorized, "unauthorized")
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := jwtManager.Validate(tokenString)
		if err != nil {
			apiresponse.Error(c, http.StatusUnauthorized, apiresponse.CodeUnauthorized, "unauthorized")
			c.Abort()
			return
		}

		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			apiresponse.Error(c, http.StatusUnauthorized, apiresponse.CodeUnauthorized, "unauthorized")
			c.Abort()
			return
		}

		c.Set(ContextUserIDKey, userID)
		c.Set(ContextUserEmailKey, claims.Email)
		c.Set(ContextUserRoleKey, claims.Role)
		c.Next()
	}
}

func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, role := range roles {
		allowed[role] = true
	}

	return func(c *gin.Context) {
		role := GetRole(c)
		if role == "" || !allowed[role] {
			apiresponse.Error(c, http.StatusForbidden, apiresponse.CodeForbidden, "forbidden")
			c.Abort()
			return
		}
		c.Next()
	}
}

func CORS(allowedOrigins []string) gin.HandlerFunc {
	originSet := make(map[string]bool, len(allowedOrigins))
	for _, o := range allowedOrigins {
		originSet[strings.TrimSpace(o)] = true
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if originSet[origin] {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func GetUserID(c *gin.Context) uuid.UUID {
	id, _ := c.Get(ContextUserIDKey)
	if uid, ok := id.(uuid.UUID); ok {
		return uid
	}
	return uuid.Nil
}

func GetRole(c *gin.Context) string {
	role, _ := c.Get(ContextUserRoleKey)
	if r, ok := role.(string); ok {
		return r
	}
	return ""
}
