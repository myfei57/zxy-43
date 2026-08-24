package sfd

import "substation/internal/device"

// handleOverLimit starts the exhaust fan first and only then raises the door
// alarm, so personnel are never alerted before ventilation begins.
func (s *Service) handleOverLimit(cfg Config, st State, concentration float64) (State, error) {
	st.Interlock = true
	if s.ctrl != nil {
		if err := s.ctrl.Execute(cfg.FanDeviceID, device.ActionStart, "sf6-overlimit"); err != nil {
			return st, err
		}
	}
	st.FanOn = true
	if s.doors != nil {
		if err := s.doors.RaiseAlarm(cfg.DoorID, "SF6 超限", concentration); err != nil {
			return st, err
		}
	}
	st.UpdatedAt = s.clk.Now()
	if err := s.save(st); err != nil {
		return State{}, err
	}
	return st, nil
}
