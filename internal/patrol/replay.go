package patrol

// Replay returns the findings of an ended patrol without appending anything.
// Ended rounds are immutable: replay only reads the ledger, so no event is
// replayed a second time.
func (s *Service) Replay(patrolID string) ([]Record, error) {
	p, err := s.getPatrol(patrolID)
	if err != nil {
		return nil, err
	}
	all, err := s.List(p.IntervalID)
	if err != nil {
		return nil, err
	}
	var out []Record
	for _, rec := range all {
		if rec.PatrolID == patrolID {
			rec.Replayed = true
			out = append(out, rec)
		}
	}
	return out, nil
}
