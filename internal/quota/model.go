package quota

import "time"

// Config sets the maximum samples per interval period.
type Config struct {
	IntervalID string `json:"interval_id"`
	MaxSamples int    `json:"max_samples"`
}

// Usage is the consumed sample quota of an interval period.
type Usage struct {
	IntervalID  string    `json:"interval_id"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	Used        int       `json:"used"`
}
