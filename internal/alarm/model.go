package alarm

import "time"

// AlarmState is the lifecycle state of an alarm.
type AlarmState string

const (
	StateOpen      AlarmState = "open"
	StateEscalated AlarmState = "escalated"
	StateConfirmed AlarmState = "confirmed"
	StateCleared   AlarmState = "cleared"
)

// Alarm is a threshold alarm for one interval/sensor.
type Alarm struct {
	ID          string        `json:"id"`
	IntervalID  string        `json:"interval_id"`
	SensorID    string        `json:"sensor_id"`
	Level       string        `json:"level"`
	State       AlarmState    `json:"state"`
	Value       float64       `json:"value"`
	Window      time.Duration `json:"window"`
	RaisedAt    time.Time     `json:"raised_at"`
	EscalatedAt time.Time     `json:"escalated_at"`
	ConfirmedAt time.Time     `json:"confirmed_at"`
	ClearedAt   time.Time     `json:"cleared_at"`
}
