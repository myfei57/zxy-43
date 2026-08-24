package env

import "time"

// Threshold is the high alarm threshold and hysteresis deadband for an
// interval.
type Threshold struct {
	IntervalID string  `json:"interval_id"`
	High       float64 `json:"high"`
	Deadband   float64 `json:"deadband"`
}

// Window is one aggregated sampling window of an interval.
type Window struct {
	ID          string    `json:"id"`
	IntervalID  string    `json:"interval_id"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	SampleCount int       `json:"sample_count"`
	MaxValue    float64   `json:"max_value"`
	Closed      bool      `json:"closed"`
	ClosedAt    time.Time `json:"closed_at"`
}

// Verdict is the hysteresis outcome of one ingested reading.
type Verdict struct {
	IntervalID string  `json:"interval_id"`
	High       bool    `json:"high"`
	Value      float64 `json:"value"`
}
