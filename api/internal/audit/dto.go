package audit

import "time"

type ListFilter struct {
	Event  string
	Search string
}

type LogResponse struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Event     string    `json:"event"`
	Data      LogData   `json:"data"`
	CreatedAt time.Time `json:"created_at"`
}

type ListResponse struct {
	Items []LogResponse `json:"items"`
	Total int64         `json:"total"`
	Page  int           `json:"page"`
	Limit int           `json:"limit"`
}

func ToLogResponse(log *UserLog) LogResponse {
	return LogResponse{
		ID:        log.ID.Hex(),
		UserID:    log.UserID,
		Event:     log.Event,
		Data:      log.Data,
		CreatedAt: log.CreatedAt,
	}
}
