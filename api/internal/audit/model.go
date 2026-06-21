package audit

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	EventUserCreated = "USER_CREATED"
	EventUserUpdated = "USER_UPDATED"
	EventUserDeleted = "USER_DELETED"
)

type LogData struct {
	TargetUserID string                 `bson:"target_user_id,omitempty" json:"target_user_id,omitempty"`
	TargetEmail  string                 `bson:"target_email,omitempty" json:"target_email,omitempty"`
	Changes      map[string]interface{} `bson:"changes,omitempty" json:"changes,omitempty"`
	Snapshot     map[string]interface{} `bson:"snapshot,omitempty" json:"snapshot,omitempty"`
}

type UserLog struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	UserID    string             `bson:"user_id" json:"user_id"`
	Event     string             `bson:"event" json:"event"`
	Data      LogData            `bson:"data" json:"data"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

type LogEvent struct {
	UserID string
	Event  string
	Data   LogData
}
