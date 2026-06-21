package audit

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockLogRepo struct {
	mu    sync.Mutex
	logs  []UserLog
	delay time.Duration
}

func (m *mockLogRepo) Insert(ctx context.Context, log *UserLog) error {
	if m.delay > 0 {
		time.Sleep(m.delay)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append(m.logs, *log)
	return nil
}

func (m *mockLogRepo) EnsureIndexes(ctx context.Context) error { return nil }
func (m *mockLogRepo) Truncate(ctx context.Context) error      { return nil }
func (m *mockLogRepo) Count(ctx context.Context) (int64, error) {
	return int64(len(m.logs)), nil
}

func (m *mockLogRepo) List(ctx context.Context, filter ListFilter, page, limit int) ([]UserLog, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	total := int64(len(m.logs))
	return append([]UserLog(nil), m.logs...), total, nil
}

func (m *mockLogRepo) FindByID(ctx context.Context, id string) (*UserLog, error) {
	return nil, ErrLogNotFound
}

func TestPublishDoesNotBlockOnMongoInsert(t *testing.T) {
	repo := &mockLogRepo{delay: 200 * time.Millisecond}
	pub := NewChannelPublisher(10, 1, repo)
	defer pub.Close(2 * time.Second)

	start := time.Now()
	pub.Publish(LogEvent{
		UserID: "actor-id",
		Event:  EventUserCreated,
		Data:   LogData{TargetUserID: "target-id"},
	})
	elapsed := time.Since(start)

	assert.Less(t, elapsed, 100*time.Millisecond, "Publish should enqueue without waiting for MongoDB")

	deadline := time.Now().Add(2 * time.Second)
	for {
		repo.mu.Lock()
		count := len(repo.logs)
		repo.mu.Unlock()
		if count >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("worker did not persist log in time")
		}
		time.Sleep(20 * time.Millisecond)
	}

	repo.mu.Lock()
	require.Len(t, repo.logs, 1)
	assert.Equal(t, EventUserCreated, repo.logs[0].Event)
	assert.Equal(t, "actor-id", repo.logs[0].UserID)
	repo.mu.Unlock()
}
