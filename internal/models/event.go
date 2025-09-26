package models

// CreatedAt is unix milliseconds (int64)
type Event struct {
	EventID      string  `json:"event_id"`
	UserID       string  `json:"user_id"`
	EventType    string  `json:"event_type"`
	Page         string  `json:"page"`
	ResponseTime float64 `json:"response_time"`
	CreatedAt    int64   `json:"created_at"` // unix ms
}
