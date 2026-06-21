package user

import "github.com/gin-gonic/gin"

func RegisterRoutes(v1 *gin.RouterGroup, h *Handler, jwtAuth, requireAdmin gin.HandlerFunc) {
	users := v1.Group("/users")
	users.Use(jwtAuth, requireAdmin)
	users.GET("", h.List)
	users.GET("/:id", h.Get)
	users.POST("", h.Create)
	users.PUT("/:id", h.Update)
	users.DELETE("/:id", h.Delete)
}
