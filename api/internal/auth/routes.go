package auth

import "github.com/gin-gonic/gin"

func RegisterRoutes(v1 *gin.RouterGroup, h *Handler, jwtAuth gin.HandlerFunc) {
	auth := v1.Group("/auth")
	auth.POST("/login", h.Login)
	v1.GET("/auth/me", jwtAuth, h.Me)
}
