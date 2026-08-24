package env

import "substation/internal/alarm"

// Hysteresis resolves an environment reading against the threshold band. The
// boundary value belongs to one side only: values inside the band keep the
// previous verdict, so the alarm cannot flap at the threshold edge.
func Hysteresis(prev bool, value, center, band float64) bool {
	return alarm.Hysteresis(prev, value, center+band, center-band)
}
