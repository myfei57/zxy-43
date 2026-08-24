package ns

import "time"

// Station is a substation master zone.
type Station struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Area      string    `json:"area"`
	CreatedAt time.Time `json:"created_at"`
}

// Interval is a monitored interval (配电室/继保室/蓄电池室) inside a station.
type Interval struct {
	ID        string `json:"id"`
	StationID string `json:"station_id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Zone      string `json:"zone"`
}
