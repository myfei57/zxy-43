package device

// CanTransition reports whether a device may move between two lifecycle
// states. Fault and maintenance states cannot be entered from a running
// control state without going through normal first.
func CanTransition(from, to DeviceState) bool {
	if from == to {
		return true
	}
	switch from {
	case StateNormal:
		return to == StateFault || to == StateMaintenance
	case StateFault:
		return to == StateNormal || to == StateMaintenance
	case StateMaintenance:
		return to == StateNormal || to == StateFault
	}
	return false
}
