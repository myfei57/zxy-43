package sensor

import "time"

// SensorKind enumerates supported sensor channels.
type SensorKind string

const (
	KindTemperature SensorKind = "temperature"
	KindHumidity    SensorKind = "humidity"
	KindSF6         SensorKind = "sf6"
)

// SensorState is the connectivity state of a sensor.
type SensorState string

const (
	SensorOnline  SensorState = "online"
	SensorOffline SensorState = "offline"
)

// Sensor is a registered sampling channel bound to an interval.
type Sensor struct {
	ID         string      `json:"id"`
	IntervalID string      `json:"interval_id"`
	Kind       SensorKind  `json:"kind"`
	Name       string      `json:"name"`
	State      SensorState `json:"state"`
	SessionID  string      `json:"session_id"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

// Session is a sampling session handle for a sensor.
type Session struct {
	ID         string    `json:"id"`
	SensorID   string    `json:"sensor_id"`
	IntervalID string    `json:"interval_id"`
	OpenedAt   time.Time `json:"opened_at"`
	ClosedAt   time.Time `json:"closed_at"`
	Active     bool      `json:"active"`
}

// Reading is one sampled value captured under a sensor session.
type Reading struct {
	ID         string     `json:"id"`
	SensorID   string     `json:"sensor_id"`
	SessionID  string     `json:"session_id"`
	IntervalID string     `json:"interval_id"`
	Kind       SensorKind `json:"kind"`
	At         time.Time  `json:"at"`
	Value      float64    `json:"value"`
}
