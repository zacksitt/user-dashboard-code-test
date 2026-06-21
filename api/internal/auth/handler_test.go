package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"user-dashboard/api/internal/platform/apiresponse"
	"user-dashboard/api/internal/platform/util"
	"user-dashboard/api/internal/user"
)

type mockUserRepo struct {
	mock.Mock
}

func (m *mockUserRepo) Create(ctx context.Context, u *user.User) error { return nil }
func (m *mockUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	args := m.Called(ctx, id)
	if u := args.Get(0); u != nil {
		return u.(*user.User), args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *mockUserRepo) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	args := m.Called(ctx, email)
	if u := args.Get(0); u != nil {
		return u.(*user.User), args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *mockUserRepo) List(ctx context.Context, filter user.ListFilter, page, limit int) ([]user.User, int64, error) {
	return nil, 0, nil
}
func (m *mockUserRepo) Update(ctx context.Context, u *user.User) error   { return nil }
func (m *mockUserRepo) SoftDelete(ctx context.Context, id uuid.UUID) error { return nil }
func (m *mockUserRepo) UpsertByEmail(ctx context.Context, u *user.User) error {
	return nil
}
func (m *mockUserRepo) Truncate(ctx context.Context) error { return nil }

func setupRouter(t *testing.T) (*gin.Engine, *mockUserRepo) {
	gin.SetMode(gin.TestMode)
	repo := new(mockUserRepo)
	jwtMgr := util.NewJWTManager("test-secret", 24)
	authMod := NewModule(repo, jwtMgr)

	r := gin.New()
	v1 := r.Group("/api/v1")
	RegisterRoutes(v1, authMod.Handler, func(c *gin.Context) { c.Next() })
	return r, repo
}

func TestLoginSuccess(t *testing.T) {
	r, repo := setupRouter(t)

	hash, _ := util.HashPassword("password123")
	u := &user.User{
		ID:           uuid.New(),
		Name:         "Admin",
		Email:        "admin@example.com",
		PasswordHash: hash,
		Status:       user.StatusActive,
	}
	repo.On("FindByEmail", mock.Anything, "admin@example.com").Return(u, nil)

	body, _ := json.Marshal(map[string]string{
		"email":    "admin@example.com",
		"password": "password123",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp apiresponse.APIResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, apiresponse.CodeSuccess, resp.Code)
}

func TestLoginInvalidPassword(t *testing.T) {
	r, repo := setupRouter(t)

	hash, _ := util.HashPassword("password123")
	u := &user.User{
		ID:           uuid.New(),
		Email:        "admin@example.com",
		PasswordHash: hash,
		Status:       user.StatusActive,
	}
	repo.On("FindByEmail", mock.Anything, "admin@example.com").Return(u, nil)

	body, _ := json.Marshal(map[string]string{
		"email":    "admin@example.com",
		"password": "wrong",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnauthorized, w.Code)
	var resp apiresponse.APIResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, apiresponse.CodeInvalidCredentials, resp.Code)
}

func TestBindLoginRequestSanitizesEmail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	body := []byte(`{"email":"  Admin@Example.COM  ","password":"secret"}`)
	c.Request = httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	req, err := bindLoginRequest(c)
	require.NoError(t, err)
	assert.Equal(t, "admin@example.com", req.Email)
}
