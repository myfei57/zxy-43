package quota

import (
	"errors"

	"substation/internal/store"
)

// Check reports whether the interval still has quota for the current period.
// Intervals without a configured cap are always allowed.
func (s *Service) Check(intervalID string) error {
	cfg, err := s.config(intervalID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		return err
	}
	u, err := s.Usage(intervalID)
	if err != nil {
		return err
	}
	if u.Used >= cfg.MaxSamples {
		return ErrQuotaExhausted
	}
	return nil
}
