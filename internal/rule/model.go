package rule

import (
	"time"

	"substation/internal/device"
)

// Rule is a versioned linkage rule with an ordered cascade of device actions.
type Rule struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	Trigger   string       `json:"trigger"`
	Version   int          `json:"version"`
	Active    bool         `json:"active"`
	Enabled   bool         `json:"enabled"`
	Actions   []RuleAction `json:"actions"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// RuleAction is one device command inside a cascade.
type RuleAction struct {
	DeviceID string        `json:"device_id"`
	Action   device.Action `json:"action"`
}

// FireRecord is the durable trace of one linkage fire.
type FireRecord struct {
	ID        string       `json:"id"`
	RuleID    string       `json:"rule_id"`
	DeviceIDs []string     `json:"device_ids"`
	At        time.Time    `json:"at"`
	Results   []FireResult `json:"results"`
}

// FireResult reports the outcome of one cascade step.
type FireResult struct {
	DeviceID string        `json:"device_id"`
	Action   device.Action `json:"action"`
	Err      string        `json:"err,omitempty"`
}
