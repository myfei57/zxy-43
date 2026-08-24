package sensor

import "time"

// Clock abstracts the time source so escalation windows and sampling cycles
// are driven by a live baseline instead of a captured one.
type Clock interface {
	Now() time.Time
}

// SystemClock returns the real wall clock.
type SystemClock struct{}

// Now returns the current wall-clock time.
func (SystemClock) Now() time.Time {
	return time.Now()
}
