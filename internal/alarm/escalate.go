package alarm

// Escalate promotes an open alarm to escalated once the current time passes
// the escalation window measured from when the alarm was raised. The window
// is always evaluated against the live clock baseline.
func (s *Service) Escalate(id string) (bool, error) {
	a, err := s.Get(id)
	if err != nil {
		return false, err
	}
	if a.State != StateOpen {
		return false, nil
	}
	baseline := s.clk.Now()
	if baseline.Sub(a.RaisedAt) < a.Window {
		return false, nil
	}
	a.State = StateEscalated
	a.EscalatedAt = baseline
	if err := s.save(a); err != nil {
		return false, err
	}
	return true, nil
}
