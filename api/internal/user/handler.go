package user

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"user-dashboard/api/internal/platform/apiresponse"
	"user-dashboard/api/internal/platform/middleware"
	"user-dashboard/api/internal/platform/util"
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
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, "invalid user id")
		return
	}

	resp, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		mapError(c, err)
		return
	}
	apiresponse.Success(c, resp)
}

func (h *Handler) Create(c *gin.Context) {
	req, err := bindCreateRequest(c)
	if err != nil {
		if valErr, ok := validationErrorFromBind(err); ok {
			apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, valErr.Message)
			return
		}
		apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, validationMessage(err))
		return
	}

	actorID := middleware.GetUserID(c)
	resp, err := h.service.Create(c.Request.Context(), actorID, req)
	if err != nil {
		mapError(c, err)
		return
	}
	apiresponse.Created(c, resp)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, "invalid user id")
		return
	}

	req, err := bindUpdateRequest(c)
	if err != nil {
		if valErr, ok := validationErrorFromBind(err); ok {
			apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, valErr.Message)
			return
		}
		apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, validationMessage(err))
		return
	}

	actorID := middleware.GetUserID(c)
	resp, err := h.service.Update(c.Request.Context(), actorID, id, req)
	if err != nil {
		mapError(c, err)
		return
	}
	apiresponse.Success(c, resp)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, "invalid user id")
		return
	}

	actorID := middleware.GetUserID(c)
	if err := h.service.Delete(c.Request.Context(), actorID, id); err != nil {
		mapError(c, err)
		return
	}
	apiresponse.Success(c, nil)
}

func mapError(c *gin.Context, err error) {
	var valErr util.ValidationError
	switch {
	case errors.As(err, &valErr):
		apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, valErr.Message)
	case errors.Is(err, ErrUserNotFound):
		apiresponse.Error(c, http.StatusNotFound, apiresponse.CodeUserNotFound, "user not found")
	case errors.Is(err, ErrUserDeleted):
		apiresponse.Error(c, http.StatusNotFound, apiresponse.CodeUserDeleted, "user is deleted")
	case errors.Is(err, ErrEmailExists):
		apiresponse.Error(c, http.StatusConflict, apiresponse.CodeEmailExists, "email already exists")
	case errors.Is(err, ErrForbidden):
		apiresponse.Error(c, http.StatusForbidden, apiresponse.CodeForbidden, "forbidden")
	default:
		apiresponse.Error(c, http.StatusInternalServerError, apiresponse.CodeInternalError, "internal server error")
	}
}
