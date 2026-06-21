package apiresponse

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	CodeSuccess            = "0000"
	CodeValidationFailed   = "1001"
	CodeInvalidCredentials = "1002"
	CodeUnauthorized       = "1003"
	CodeUserNotFound       = "1004"
	CodeEmailExists        = "1005"
	CodeUserDeleted        = "1006"
	CodeForbidden          = "1007"
	CodeInternalError      = "9999"
)

type APIResponse struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{Code: CodeSuccess, Message: "success", Data: data})
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, APIResponse{Code: CodeSuccess, Message: "success", Data: data})
}

func Error(c *gin.Context, httpStatus int, code, message string) {
	c.JSON(httpStatus, APIResponse{Code: code, Message: message})
}
