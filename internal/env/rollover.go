package env

import (
	"github.com/google/uuid"

	"substation/internal/sensor"
)

// rollover places a reading into the correct sampling window. Windows are
// half-open [Start, End): a reading at exactly End opens the next window, so
// every sampling period is covered exactly once without gaps.
func (s *Service) rollover(r sensor.Reading) (Window, error) {
	idx, err := s.Windows(r.IntervalID)
	if err != nil {
		return Window{}, err
	}
	if len(idx) == 0 {
		start := r.At.Truncate(s.period)
		w := Window{
			ID:         uuid.NewString(),
			IntervalID: r.IntervalID,
			Start:      start,
			End:        start.Add(s.period),
		}
		if err := s.appendWindow(w); err != nil {
			return Window{}, err
		}
		if err := s.appendSample(w, r); err != nil {
			return Window{}, err
		}
		return w, nil
	}
	cur := idx[len(idx)-1]
	if r.At.Before(cur.End) {
		cur.SampleCount++
		if r.Value > cur.MaxValue {
			cur.MaxValue = r.Value
		}
		if err := s.replaceWindow(cur); err != nil {
			return Window{}, err
		}
		if err := s.appendSample(cur, r); err != nil {
			return Window{}, err
		}
		return cur, nil
	}
	cur.Closed = true
	cur.ClosedAt = s.clk.Now()
	if err := s.replaceWindow(cur); err != nil {
		return Window{}, err
	}
	next := Window{
		ID:         uuid.NewString(),
		IntervalID: r.IntervalID,
		Start:      cur.End.Add(s.period),
		End:        cur.End.Add(2 * s.period),
	}
	if err := s.appendWindow(next); err != nil {
		return Window{}, err
	}
	if err := s.appendSample(next, r); err != nil {
		return Window{}, err
	}
	return next, nil
}
