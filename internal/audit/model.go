package audit

import "time"

// Event is one audit record of an operation.
type Event struct {
	ID       string    `json:"id"`
	Type     string    `json:"type"`
	EntityID string    `json:"entity_id"`
	Message  string    `json:"message"`
	Success  bool      `json:"success"`
	At       time.Time `json:"at"`
	Seq      int       `json:"seq"`
}
