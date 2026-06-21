package audit

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repository interface {
	Insert(ctx context.Context, log *UserLog) error
	EnsureIndexes(ctx context.Context) error
	Truncate(ctx context.Context) error
	Count(ctx context.Context) (int64, error)
	List(ctx context.Context, filter ListFilter, page, limit int) ([]UserLog, int64, error)
	FindByID(ctx context.Context, id string) (*UserLog, error)
}

type MongoRepository struct {
	collection *mongo.Collection
}

func NewMongoRepository(db *mongo.Database, collectionName string) *MongoRepository {
	return &MongoRepository{
		collection: db.Collection(collectionName),
	}
}

func (r *MongoRepository) Insert(ctx context.Context, log *UserLog) error {
	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now().UTC()
	}
	_, err := r.collection.InsertOne(ctx, log)
	return err
}

func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "created_at", Value: -1}},
			Options: options.Index(),
		},
		{
			Keys:    bson.D{{Key: "user_id", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index(),
		},
		{
			Keys:    bson.D{{Key: "data.target_user_id", Value: 1}},
			Options: options.Index(),
		},
	}
	_, err := r.collection.Indexes().CreateMany(ctx, indexes)
	return err
}

func (r *MongoRepository) Truncate(ctx context.Context) error {
	return r.collection.Drop(ctx)
}

func (r *MongoRepository) Count(ctx context.Context) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{})
}

func (r *MongoRepository) List(ctx context.Context, filter ListFilter, page, limit int) ([]UserLog, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	query := bson.M{}
	if filter.Event != "" {
		query["event"] = filter.Event
	}
	if filter.Search != "" {
		term := filter.Search
		query["$or"] = []bson.M{
			{"user_id": bson.M{"$regex": term, "$options": "i"}},
			{"data.target_user_id": bson.M{"$regex": term, "$options": "i"}},
			{"data.target_email": bson.M{"$regex": term, "$options": "i"}},
		}
	}

	total, err := r.collection.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	skip := int64((page - 1) * limit)
	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetSkip(skip).
		SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, query, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var logs []UserLog
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, 0, err
	}
	if logs == nil {
		logs = []UserLog{}
	}

	return logs, total, nil
}

func (r *MongoRepository) FindByID(ctx context.Context, id string) (*UserLog, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, ErrInvalidLogID
	}

	var log UserLog
	err = r.collection.FindOne(ctx, bson.M{"_id": oid}).Decode(&log)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrLogNotFound
		}
		return nil, err
	}
	return &log, nil
}
