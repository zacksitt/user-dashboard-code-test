package user

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"user-dashboard/api/internal/audit"
)

type mockRepo struct {
	mock.Mock
}

func (m *mockRepo) Create(ctx context.Context, user *User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}
func (m *mockRepo) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
	args := m.Called(ctx, id)
	if u := args.Get(0); u != nil {
		return u.(*User), args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *mockRepo) FindByEmail(ctx context.Context, email string) (*User, error) {
	args := m.Called(ctx, email)
	if u := args.Get(0); u != nil {
		return u.(*User), args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *mockRepo) List(ctx context.Context, filter ListFilter, page, limit int) ([]User, int64, error) {
	args := m.Called(ctx, filter, page, limit)
	return args.Get(0).([]User), args.Get(1).(int64), args.Error(2)
}
func (m *mockRepo) Update(ctx context.Context, user *User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}
func (m *mockRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
func (m *mockRepo) UpsertByEmail(ctx context.Context, user *User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}
func (m *mockRepo) Truncate(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

type mockPublisher struct {
	mock.Mock
}

func (m *mockPublisher) Publish(event audit.LogEvent) {
	m.Called(event)
}
func (m *mockPublisher) Close(timeout time.Duration) {
	m.Called(timeout)
}

func TestServiceCreate(t *testing.T) {
	repo := new(mockRepo)
	pub := new(mockPublisher)
	svc := NewService(repo, pub)
	actorID := uuid.New()

	repo.On("Create", mock.Anything, mock.AnythingOfType("*user.User")).Return(nil)
	pub.On("Publish", mock.AnythingOfType("audit.LogEvent")).Return()

	resp, err := svc.Create(context.Background(), actorID, CreateRequest{
		Name:     "Bob",
		Email:    "bob@example.com",
		Password: "password123",
	})
	require.NoError(t, err)
	assert.Equal(t, "Bob", resp.Name)
	assert.Equal(t, StatusActive, resp.Status)
	assert.Equal(t, RoleAdmin, resp.Role)
	repo.AssertExpectations(t)
	pub.AssertExpectations(t)
}

func TestServiceCreateDuplicateEmail(t *testing.T) {
	repo := new(mockRepo)
	pub := new(mockPublisher)
	svc := NewService(repo, pub)
	actorID := uuid.New()

	repo.On("Create", mock.Anything, mock.Anything).Return(ErrEmailExists)

	_, err := svc.Create(context.Background(), actorID, CreateRequest{
		Name:     "Bob",
		Email:    "bob@example.com",
		Password: "password123",
	})
	assert.ErrorIs(t, err, ErrEmailExists)
}

func TestServiceDeleteSoftDelete(t *testing.T) {
	repo := new(mockRepo)
	pub := new(mockPublisher)
	svc := NewService(repo, pub)

	targetID := uuid.New()
	actorID := uuid.New()
	u := &User{
		ID:     targetID,
		Name:   "Alice",
		Email:  "alice@example.com",
		Status: StatusActive,
	}

	repo.On("FindByID", mock.Anything, targetID).Return(u, nil)
	repo.On("SoftDelete", mock.Anything, targetID).Return(nil)
	pub.On("Publish", mock.MatchedBy(func(e audit.LogEvent) bool {
		return e.Event == audit.EventUserDeleted
	})).Return()

	err := svc.Delete(context.Background(), actorID, targetID)
	require.NoError(t, err)
}

func TestServiceUpdatePromoteRole(t *testing.T) {
	repo := new(mockRepo)
	pub := new(mockPublisher)
	svc := NewService(repo, pub)

	actorID := uuid.New()
	targetID := uuid.New()
	actor := &User{ID: actorID, Role: RoleSuperAdmin, Status: StatusActive}
	target := &User{
		ID:     targetID,
		Name:   "Alice",
		Email:  "alice@example.com",
		Role:   RoleAdmin,
		Status: StatusActive,
	}
	superRole := RoleSuperAdmin

	repo.On("FindByID", mock.Anything, targetID).Return(target, nil).Once()
	repo.On("FindByID", mock.Anything, actorID).Return(actor, nil).Once()
	repo.On("Update", mock.Anything, mock.MatchedBy(func(u *User) bool {
		return u.Role == RoleSuperAdmin
	})).Return(nil)
	pub.On("Publish", mock.MatchedBy(func(e audit.LogEvent) bool {
		roleChange, ok := e.Data.Changes["role"].(map[string]string)
		return ok && roleChange["from"] == "ADMIN" && roleChange["to"] == "SUPERADMIN"
	})).Return()

	resp, err := svc.Update(context.Background(), actorID, targetID, UpdateRequest{
		Name: target.Name,
		Email: target.Email,
		Role:  &superRole,
	})
	require.NoError(t, err)
	assert.Equal(t, RoleSuperAdmin, resp.Role)
}

func TestServiceUpdateDowngradeForbidden(t *testing.T) {
	repo := new(mockRepo)
	pub := new(mockPublisher)
	svc := NewService(repo, pub)

	actorID := uuid.New()
	targetID := uuid.New()
	actor := &User{ID: actorID, Role: RoleSuperAdmin, Status: StatusActive}
	target := &User{
		ID:     targetID,
		Name:   "Alice",
		Email:  "alice@example.com",
		Role:   RoleSuperAdmin,
		Status: StatusActive,
	}
	adminRole := RoleAdmin

	repo.On("FindByID", mock.Anything, targetID).Return(target, nil).Once()
	repo.On("FindByID", mock.Anything, actorID).Return(actor, nil).Once()

	_, err := svc.Update(context.Background(), actorID, targetID, UpdateRequest{
		Name: target.Name,
		Email: target.Email,
		Role:  &adminRole,
	})
	assert.ErrorIs(t, err, ErrForbidden)
}
