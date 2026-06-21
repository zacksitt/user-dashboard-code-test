package audit

import "github.com/gin-gonic/gin"

func RegisterRoutes(v1 *gin.RouterGroup, h *Handler, jwtAuth, requireSuperAdmin gin.HandlerFunc) {
	logs := v1.Group("/logs")
	logs.Use(jwtAuth, requireSuperAdmin)
	logs.GET("", h.List)
	logs.GET("/:id", h.Get)
}
