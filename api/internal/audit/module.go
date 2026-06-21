package audit

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"

	"user-dashboard/api/internal/platform/config"
)

type Module struct {
	Repo      Repository
	Publisher Publisher
	Service   *Service
	Handler   *Handler
}

func NewModule(mongoDB *mongo.Database, cfg *config.Config) (*Module, error) {
	repo := NewMongoRepository(mongoDB, cfg.MongoCollection)
	if err := repo.EnsureIndexes(context.Background()); err != nil {
		return nil, err
	}

	publisher := NewChannelPublisher(cfg.LogChannelBuffer, cfg.LogWorkerCount, repo)
	svc := NewService(repo)
	handler := NewHandler(svc)
	return &Module{
		Repo:      repo,
		Publisher: publisher,
		Service:   svc,
		Handler:   handler,
	}, nil
}

func (m *Module) Close(timeout time.Duration) {
	if m.Publisher != nil {
		m.Publisher.Close(timeout)
	}
}
