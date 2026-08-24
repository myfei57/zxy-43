package sfd

import "time"

// Config binds the SF6 limit, recovery band and the fan/door for an interval.
type Config struct {
	IntervalID   string  `json:"interval_id"`
	Limit        float64 `json:"limit"`
	RecoveryBand float64 `json:"recovery_band"`
	FanDeviceID  string  `json:"fan_device_id"`
	DoorID       string  `json:"door_id"`
}

// State is the current SF6 interlock state of an interval.
type State struct {
	IntervalID    string    `json:"interval_id"`
	Concentration float64   `json:"concentration"`
	Interlock     bool      `json:"interlock"`
	FanOn         bool      `json:"fan_on"`
	UpdatedAt     time.Time `json:"updated_at"`
}
