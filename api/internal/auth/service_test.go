package auth

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"user-dashboard/api/internal/platform/util"
	"user-dashboard/api/internal/user"
)

type mockUserReader struct {
	mock.Mock
}

func (m *mockUserReader) FindByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	args := m.Called(ctx, id)
	if u := args.Get(0); u != nil {
		return u.(*user.User), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockUserReader) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	args := m.Called(ctx, email)
	if u := args.Get(0); u != nil {
		return u.(*user.User), args.Error(1)
	}
	return nil, args.Error(1)
}

func TestServiceLogin(t *testing.T) {
	reader := new(mockUserReader)
	jwtMgr := util.NewJWTManager("secret", 24)
	svc := NewService(reader, jwtMgr)

	hash, _ := util.HashPassword("password123")
	u := &user.User{
		ID:           uuid.New(),
		Email:        "admin@example.com",
		PasswordHash: hash,
		Status:       user.StatusActive,
		Name:         "Admin",
	}

	reader.On("FindByEmail", mock.Anything, "admin@example.com").Return(u, nil)

	resp, err := svc.Login(context.Background(), LoginRequest{
		Email:    "admin@example.com",
		Password: "password123",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Token)
	assert.Equal(t, u.Email, resp.User.Email)
}

func TestServiceInvalidPassword(t *testing.T) {
	reader := new(mockUserReader)
	jwtMgr := util.NewJWTManager("secret", 24)
	svc := NewService(reader, jwtMgr)

	hash, _ := util.HashPassword("password123")
	u := &user.User{
		ID:           uuid.New(),
		Email:        "admin@example.com",
		PasswordHash: hash,
		Status:       user.StatusActive,
	}

	reader.On("FindByEmail", mock.Anything, "admin@example.com").Return(u, nil)

	_, err := svc.Login(context.Background(), LoginRequest{
		Email:    "admin@example.com",
		Password: "wrongpassword",
	})
	assert.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestServiceDeletedUser(t *testing.T) {
	reader := new(mockUserReader)
	jwtMgr := util.NewJWTManager("secret", 24)
	svc := NewService(reader, jwtMgr)

	hash, _ := util.HashPassword("password123")
	u := &user.User{
		ID:           uuid.New(),
		Email:        "deleted@example.com",
		PasswordHash: hash,
		Status:       user.StatusDeleted,
	}

	reader.On("FindByEmail", mock.Anything, "deleted@example.com").Return(u, nil)

	_, err := svc.Login(context.Background(), LoginRequest{
		Email:    "deleted@example.com",
		Password: "password123",
	})
	assert.ErrorIs(t, err, ErrInvalidCredentials)
}
