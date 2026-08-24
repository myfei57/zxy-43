package patrol

import "time"

// Patrol is one inspection round of an interval.
type Patrol struct {
	ID         string    `json:"id"`
	IntervalID string    `json:"interval_id"`
	StartedAt  time.Time `json:"started_at"`
	EndedAt    time.Time `json:"ended_at"`
	Status     string    `json:"status"`
}

// Record is one inspection finding.
type Record struct {
	ID         string    `json:"id"`
	PatrolID   string    `json:"patrol_id"`
	IntervalID string    `json:"interval_id"`
	DeviceID   string    `json:"device_id"`
	Result     string    `json:"result"`
	At         time.Time `json:"at"`
	Replayed   bool      `json:"replayed"`
	Seq        int       `json:"seq"`
}
