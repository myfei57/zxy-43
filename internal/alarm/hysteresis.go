package alarm

// Hysteresis is the shared band verdict: a value at or above onAt turns the
// state on, a value at or below offAt turns it off, and values inside the
// band keep the previous state.
func Hysteresis(prev bool, value, onAt, offAt float64) bool {
	if onAt <= offAt {
		return prev
	}
	if value >= onAt {
		return true
	}
	if value <= offAt {
		return false
	}
	return prev
}
