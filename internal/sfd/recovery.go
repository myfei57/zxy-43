package sfd

import "substation/internal/alarm"

// recovery decides whether the interlock stays on. The concentration must
// fall below limit-recoveryBand before the interlock clears; values inside
// the band keep the current state so the interlock cannot toggle at the
// threshold.
func recovery(cfg Config, st State, concentration float64) bool {
	return alarm.Hysteresis(st.Interlock, concentration, cfg.Limit, cfg.Limit-cfg.RecoveryBand)
}
