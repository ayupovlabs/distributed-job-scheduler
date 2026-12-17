package jobs

import (
	"encoding/json"
	"time"
)

type JobResponse struct {
	ID        string          `json:"id"`
	Payload   json.RawMessage `json:"payload"`
	Status    Status          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}
