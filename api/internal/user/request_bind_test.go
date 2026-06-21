package user

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"user-dashboard/api/internal/platform/apiresponse"
)

func TestBindCreateRequestRejectsNonStringName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/users", func(c *gin.Context) {
		_, err := bindCreateRequest(c)
		if err != nil {
			valErr, ok := validationErrorFromBind(err)
			require.True(t, ok)
			apiresponse.Error(c, http.StatusBadRequest, apiresponse.CodeValidationFailed, valErr.Message)
			return
		}
		c.Status(http.StatusOK)
	})

	body := []byte(`{"name":123,"email":"bob@example.com","password":"password123"}`)
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
	var resp apiresponse.APIResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "name contains invalid characters", resp.Message)
}

func TestBindCreateRequestRejectsHTMLName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	body := []byte(`{"name":"<p></p>","email":"bob@example.com","password":"password123"}`)
	c.Request = httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, err := bindCreateRequest(c)
	require.Error(t, err)
	valErr, ok := validationErrorFromBind(err)
	require.True(t, ok)
	assert.Equal(t, "name contains invalid characters", valErr.Message)
}

func TestBindCreateRequestRejectsSQLInjectionName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	body := []byte(`{"name":"select * billing.user;","email":"bob@example.com","password":"password123"}`)
	c.Request = httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, err := bindCreateRequest(c)
	require.Error(t, err)
	valErr, ok := validationErrorFromBind(err)
	require.True(t, ok)
	assert.Equal(t, "name contains invalid characters", valErr.Message)
}

func TestBindCreateRequestWhitespaceName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	body := []byte(`{"name":"   ","email":"bob@example.com","password":"password123"}`)
	c.Request = httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, err := bindCreateRequest(c)
	require.Error(t, err)
	valErr, ok := validationErrorFromBind(err)
	require.True(t, ok)
	assert.Equal(t, "name is required", valErr.Message)
}

func TestBindCreateRequestInvalidEmail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	body := []byte(`{"name":"Bob","email":"invalid","password":"password123"}`)
	c.Request = httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, err := bindCreateRequest(c)
	require.Error(t, err)
	valErr, ok := validationErrorFromBind(err)
	require.True(t, ok)
	assert.Equal(t, "email must be a valid email address", valErr.Message)
}

func TestBindCreateRequestShortPassword(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	body := []byte(`{"name":"Bob","email":"bob@example.com","password":"short"}`)
	c.Request = httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, err := bindCreateRequest(c)
	require.Error(t, err)
	valErr, ok := validationErrorFromBind(err)
	require.True(t, ok)
	assert.Equal(t, "password must be at least 8 characters", valErr.Message)
}
