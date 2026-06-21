package audit

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"user-dashboard/api/internal/platform/apiresponse"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	filter := ListFilter{
		Event:  strings.TrimSpace(c.Query("event")),
		Search: strings.TrimSpace(c.Query("search")),
	}

	resp, err := h.service.List(c.Request.Context(), filter, page, limit)
	if err != nil {
		apiresponse.Error(c, http.StatusInternalServerError, apiresponse.CodeInternalError, "internal server error")
		return
	}
	apiresponse.Success(c, resp)
}

func (h *Handler) Get(c *gin.Context) {
	resp, err := h.service.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		mapError(c, err)
		return
	}
	apiresponse.Success(c, resp)
}

func mapError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrLogNotFound):
		apiresponse.Error(c, http.StatusNotFound, apiresponse.CodeUserNotFound, "log not found")
	case errors.Is(err, ErrInvalidLogID):
		apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, "invalid log id")
	default:
		apiresponse.Error(c, http.StatusInternalServerError, apiresponse.CodeInternalError, "internal server error")
	}
}
