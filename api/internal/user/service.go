package user

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"user-dashboard/api/internal/audit"
	"user-dashboard/api/internal/platform/util"
)

type Service struct {
	repo       Repository
	publisher  audit.Publisher
}

func NewService(repo Repository, publisher audit.Publisher) *Service {
	return &Service{
		repo:      repo,
		publisher: publisher,
	}
}

func (s *Service) List(ctx context.Context, filter ListFilter, page, limit int) (*ListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	users, total, err := s.repo.List(ctx, filter, page, limit)
	if err != nil {
		return nil, err
	}

	items := make([]Response, len(users))
	for i, u := range users {
		items[i] = ToResponse(&u)
	}

	return &ListResponse{
		Items: items,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*Response, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, MapRepoError(err)
	}
	resp := ToResponse(user)
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, actorID uuid.UUID, req CreateRequest) (*Response, error) {
	hash, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &User{
		ID:           uuid.New(),
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         RoleAdmin,
		Status:       StatusActive,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, MapRepoError(err)
	}

	s.publisher.Publish(audit.LogEvent{
		UserID: actorID.String(),
		Event:  audit.EventUserCreated,
		Data: audit.LogData{
			TargetUserID: user.ID.String(),
			TargetEmail:  user.Email,
			Snapshot: map[string]interface{}{
				"name":   user.Name,
				"email":  user.Email,
				"status": string(user.Status),
				"role":   string(user.Role),
			},
		},
	})

	resp := ToResponse(user)
	return &resp, nil
}

func (s *Service) Update(ctx context.Context, actorID, targetID uuid.UUID, req UpdateRequest) (*Response, error) {
	user, err := s.repo.FindByID(ctx, targetID)
	if err != nil {
		return nil, MapRepoError(err)
	}

	if user.Status == StatusDeleted {
		return nil, ErrUserDeleted
	}

	changes := make(map[string]interface{})

	if user.Name != req.Name {
		changes["name"] = map[string]string{"from": user.Name, "to": req.Name}
		user.Name = req.Name
	}
	if user.Email != req.Email {
		changes["email"] = map[string]string{"from": user.Email, "to": req.Email}
		user.Email = req.Email
	}
	if req.Password != nil && *req.Password != "" {
		hash, err := util.HashPassword(*req.Password)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = hash
	}

	if req.Role != nil && *req.Role != user.Role {
		if err := s.applyRoleChange(ctx, actorID, targetID, user, *req.Role, changes); err != nil {
			return nil, err
		}
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, MapRepoError(err)
	}

	if len(changes) > 0 {
		s.publisher.Publish(audit.LogEvent{
			UserID: actorID.String(),
			Event:  audit.EventUserUpdated,
			Data: audit.LogData{
				TargetUserID: user.ID.String(),
				TargetEmail:  user.Email,
				Changes:      changes,
			},
		})
	}

	resp := ToResponse(user)
	return &resp, nil
}

func (s *Service) applyRoleChange(ctx context.Context, actorID, targetID uuid.UUID, user *User, requested Role, changes map[string]interface{}) error {
	if actorID == targetID {
		return ErrForbidden
	}

	actor, err := s.repo.FindByID(ctx, actorID)
	if err != nil {
		return MapRepoError(err)
	}
	if actor.Role != RoleSuperAdmin {
		return ErrForbidden
	}

	if user.Role == RoleAdmin && requested == RoleSuperAdmin {
		changes["role"] = map[string]string{"from": string(RoleAdmin), "to": string(RoleSuperAdmin)}
		user.Role = RoleSuperAdmin
		return nil
	}

	return ErrForbidden
}

func (s *Service) Delete(ctx context.Context, actorID, targetID uuid.UUID) error {
	user, err := s.repo.FindByID(ctx, targetID)
	if err != nil {
		return MapRepoError(err)
	}

	if user.Status == StatusDeleted {
		return ErrUserDeleted
	}

	if err := s.repo.SoftDelete(ctx, targetID); err != nil {
		return MapRepoError(err)
	}

	s.publisher.Publish(audit.LogEvent{
		UserID: actorID.String(),
		Event:  audit.EventUserDeleted,
		Data: audit.LogData{
			TargetUserID: user.ID.String(),
			TargetEmail:  user.Email,
			Changes: map[string]interface{}{
				"status": map[string]string{"from": "ACTIVE", "to": "DELETED"},
			},
			Snapshot: map[string]interface{}{
				"name":  user.Name,
				"email": user.Email,
			},
		},
	})

	return nil
}

type Module struct {
	Repo    Repository
	Service *Service
	Handler *Handler
}

func NewModule(db *gorm.DB, publisher audit.Publisher) *Module {
	repo := NewGormRepository(db)
	svc := NewService(repo, publisher)
	handler := NewHandler(svc)
	return &Module{
		Repo:    repo,
		Service: svc,
		Handler: handler,
	}
}

// Reader exposes read-only user access for other modules (e.g. auth).
type Reader interface {
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)
}

var _ Reader = (*GormRepository)(nil)
