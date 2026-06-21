package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"user-dashboard/api/internal/platform/apiresponse"
	"user-dashboard/api/internal/platform/middleware"
	"user-dashboard/api/internal/platform/util"
	"user-dashboard/api/internal/user"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Login(c *gin.Context) {
	req, err := bindLoginRequest(c)
	if err != nil {
		if valErr, ok := validationErrorFromBind(err); ok {
			apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, valErr.Message)
			return
		}
		apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, validationMessage(err))
		return
	}

	resp, err := h.service.Login(c.Request.Context(), req)
	if err != nil {
		var valErr util.ValidationError
		if errors.As(err, &valErr) {
			apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, valErr.Message)
			return
		}
		if errors.Is(err, ErrInvalidCredentials) {
			apiresponse.Error(c, http.StatusUnauthorized, apiresponse.CodeInvalidCredentials, "invalid credentials")
			return
		}
		apiresponse.Error(c, http.StatusInternalServerError, apiresponse.CodeInternalError, "internal server error")
		return
	}

	apiresponse.Success(c, resp)
}

func (h *Handler) Me(c *gin.Context) {
	userID := middleware.GetUserID(c)
	resp, err := h.service.GetMe(c.Request.Context(), userID)
	if err != nil {
		mapError(c, err)
		return
	}
	apiresponse.Success(c, resp)
}

func mapError(c *gin.Context, err error) {
	var valErr util.ValidationError
	switch {
	case errors.As(err, &valErr):
		apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, valErr.Message)
	case errors.Is(err, user.ErrUserNotFound):
		apiresponse.Error(c, http.StatusNotFound, apiresponse.CodeUserNotFound, "user not found")
	case errors.Is(err, user.ErrUserDeleted):
		apiresponse.Error(c, http.StatusNotFound, apiresponse.CodeUserDeleted, "user is deleted")
	case errors.Is(err, ErrInvalidCredentials):
		apiresponse.Error(c, http.StatusUnauthorized, apiresponse.CodeInvalidCredentials, "invalid credentials")
	default:
		apiresponse.Error(c, http.StatusInternalServerError, apiresponse.CodeInternalError, "internal server error")
	}
}
