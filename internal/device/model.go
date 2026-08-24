package device

import "time"

// DeviceKind enumerates auxiliary device types.
type DeviceKind string

const (
	KindFan  DeviceKind = "fan"
	KindPump DeviceKind = "pump"
	KindAC   DeviceKind = "ac"
	KindVent DeviceKind = "vent"
)

// DeviceState is the lifecycle state of an auxiliary device.
type DeviceState string

const (
	StateNormal      DeviceState = "normal"
	StateFault       DeviceState = "fault"
	StateMaintenance DeviceState = "maintenance"
)

// Action is a control command issued to a device.
type Action string

const (
	ActionStart Action = "start"
	ActionStop  Action = "stop"
)

// Device is an auxiliary device registered to an interval.
type Device struct {
	ID            string      `json:"id"`
	StationID     string      `json:"station_id"`
	IntervalID    string      `json:"interval_id"`
	Kind          DeviceKind  `json:"kind"`
	Name          string      `json:"name"`
	State         DeviceState `json:"state"`
	Running       bool        `json:"running"`
	BoundSensorID string      `json:"bound_sensor_id"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

// CommandRecord is an append-only trace of every control command.
type CommandRecord struct {
	ID         string    `json:"id"`
	DeviceID   string    `json:"device_id"`
	IntervalID string    `json:"interval_id"`
	Action     Action    `json:"action"`
	At         time.Time `json:"at"`
	Seq        int       `json:"seq"`
	Success    bool      `json:"success"`
	Note       string    `json:"note"`
}
