package quota

import (
	"errors"
	"time"

	"substation/internal/sensor"
	"substation/internal/store"
)

// ErrQuotaExhausted is returned when the interval used up its sample quota.
var ErrQuotaExhausted = errors.New("sample quota exhausted")

// Service tracks per-period sample usage of each interval.
type Service struct {
	root   *store.Root
	clk    sensor.Clock
	period time.Duration
}

// New creates the quota service with a fixed usage period.
func New(root *store.Root, clk sensor.Clock, period time.Duration) *Service {
	return &Service{root: root, clk: clk, period: period}
}

// Configure sets the sample cap for an interval.
func (s *Service) Configure(intervalID string, max int) error {
	cfg := Config{IntervalID: intervalID, MaxSamples: max}
	return store.WriteJSONAtomic(s.root.Join("quota", "config", intervalID+".json"), cfg)
}

// Usage returns the consumed quota of the current period, rolling the counter
// over when the period changes.
func (s *Service) Usage(intervalID string) (Usage, error) {
	var u Usage
	err := store.ReadJSON(s.root.Join("quota", "usage", intervalID+".json"), &u)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			start := s.clk.Now().Truncate(s.period)
			return Usage{IntervalID: intervalID, PeriodStart: start, PeriodEnd: start.Add(s.period)}, nil
		}
		return Usage{}, err
	}
	start := s.clk.Now().Truncate(s.period)
	if !u.PeriodStart.Equal(start) {
		u.PeriodStart = start
		u.PeriodEnd = start.Add(s.period)
		u.Used = 0
		if err := s.saveUsage(u); err != nil {
			return Usage{}, err
		}
	}
	return u, nil
}

// Consume increments the used count after a successful sample.
func (s *Service) Consume(intervalID string) error {
	u, err := s.Usage(intervalID)
	if err != nil {
		return err
	}
	u.Used++
	return s.saveUsage(u)
}

func (s *Service) config(intervalID string) (Config, error) {
	var cfg Config
	err := store.ReadJSON(s.root.Join("quota", "config", intervalID+".json"), &cfg)
	return cfg, err
}

func (s *Service) saveUsage(u Usage) error {
	return store.WriteJSONAtomic(s.root.Join("quota", "usage", u.IntervalID+".json"), u)
}
