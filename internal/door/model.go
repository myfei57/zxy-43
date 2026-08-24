package door

import "time"

// Door is a registered access point.
type Door struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	IntervalID string `json:"interval_id"`
}

// DoorAlarm is an interlock alarm raised against a door.
type DoorAlarm struct {
	ID      string    `json:"id"`
	DoorID  string    `json:"door_id"`
	Message string    `json:"message"`
	Value   float64   `json:"value"`
	At      time.Time `json:"at"`
	Seq     int       `json:"seq"`
}

// Decision is the outcome of a door access request.
type Decision struct {
	DoorID    string    `json:"door_id"`
	SubjectID string    `json:"subject_id"`
	GrantID   string    `json:"grant_id"`
	Allowed   bool      `json:"allowed"`
	Reason    string    `json:"reason"`
	At        time.Time `json:"at"`
}

// AccessRecord is the persisted trace of every access attempt.
type AccessRecord struct {
	ID        string    `json:"id"`
	DoorID    string    `json:"door_id"`
	SubjectID string    `json:"subject_id"`
	Allowed   bool      `json:"allowed"`
	At        time.Time `json:"at"`
	Seq       int       `json:"seq"`
}
