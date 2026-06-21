package auth

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"user-dashboard/api/internal/platform/util"
	"user-dashboard/api/internal/user"
)

type Service struct {
	users      user.Reader
	jwtManager *util.JWTManager
}

func NewService(users user.Reader, jwtManager *util.JWTManager) *Service {
	return &Service{
		users:      users,
		jwtManager: jwtManager,
	}
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	u, err := s.users.FindByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if u.Status == user.StatusDeleted {
		return nil, ErrInvalidCredentials
	}

	if !util.CheckPassword(u.PasswordHash, req.Password) {
		return nil, ErrInvalidCredentials
	}

	token, err := s.jwtManager.Generate(u.ID, u.Email, string(u.Role))
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token: token,
		User:  user.ToResponse(u),
	}, nil
}

func (s *Service) GetMe(ctx context.Context, userID uuid.UUID) (*user.Response, error) {
	u, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if u.Status == user.StatusDeleted {
		return nil, user.ErrUserDeleted
	}
	resp := user.ToResponse(u)
	return &resp, nil
}

type Module struct {
	Service *Service
	Handler *Handler
}

func NewModule(users user.Reader, jwtManager *util.JWTManager) *Module {
	svc := NewService(users, jwtManager)
	handler := NewHandler(svc)
	return &Module{
		Service: svc,
		Handler: handler,
	}
}
