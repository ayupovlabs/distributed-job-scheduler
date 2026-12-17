package jobs

import (
	"encoding/json"
	"errors"
)

type CreateJobRequest struct {
	Payload json.RawMessage `json:"payload"`
}

func (r CreateJobRequest) Validate() error {
	if len(r.Payload) == 0 {
		return errors.New("payload is required")
	}

	if !json.Valid(r.Payload) {
		return errors.New("payload must be valid JSON")
	}

	if string(r.Payload) == "null" {
		return errors.New("payload must not be null")
	}

	var payload map[string]json.RawMessage

	if err := json.Unmarshal(r.Payload, &payload); err != nil {
		return errors.New("payload must be a JSON object")
	}

	if payload == nil {
		return errors.New("payload must be a JSON object")
	}

	return nil
}
