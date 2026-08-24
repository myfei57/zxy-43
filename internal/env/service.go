package env

import (
	"encoding/json"
	"errors"
	"time"

	"substation/internal/alarm"
	"substation/internal/sensor"
	"substation/internal/store"
)

// Service aggregates sensor readings into contiguous sampling windows and
// derives the hysteresis verdict for the alarm chain.
type Service struct {
	root     *store.Root
	clk      sensor.Clock
	alarms   *alarm.Service
	period   time.Duration
	verdicts map[string]bool
}

// New creates the environment service with a fixed sampling period.
func New(root *store.Root, clk sensor.Clock, alarms *alarm.Service, period time.Duration) *Service {
	return &Service{root: root, clk: clk, alarms: alarms, period: period, verdicts: map[string]bool{}}
}

// SetThreshold persists the alarm threshold for an interval.
func (s *Service) SetThreshold(intervalID string, high, deadband float64) error {
	th := Threshold{IntervalID: intervalID, High: high, Deadband: deadband}
	return store.WriteJSONAtomic(s.root.Join("env", "thresholds", intervalID+".json"), th)
}

// Threshold returns the current threshold of an interval.
func (s *Service) Threshold(intervalID string) (Threshold, error) {
	var th Threshold
	err := store.ReadJSON(s.root.Join("env", "thresholds", intervalID+".json"), &th)
	return th, err
}

// Ingest rolls the reading into the sampling window, computes the hysteresis
// verdict and reconciles the alarm state.
func (s *Service) Ingest(r sensor.Reading) (Verdict, error) {
	if _, err := s.rollover(r); err != nil {
		return Verdict{}, err
	}
	th, err := s.Threshold(r.IntervalID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Verdict{IntervalID: r.IntervalID, Value: r.Value}, nil
		}
		return Verdict{}, err
	}
	prev := s.verdicts[r.IntervalID]
	high := Hysteresis(prev, r.Value, th.High, th.Deadband)
	s.verdicts[r.IntervalID] = high
	if err := s.alarms.Evaluate(r, high); err != nil {
		return Verdict{}, err
	}
	return Verdict{IntervalID: r.IntervalID, High: high, Value: r.Value}, nil
}

// Windows returns the materialized sampling windows of an interval.
func (s *Service) Windows(intervalID string) ([]Window, error) {
	var idx []Window
	err := store.ReadJSON(s.root.Join("env", "windows", intervalID, "index.json"), &idx)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return idx, nil
}

// Samples returns the sample records persisted inside a window.
func (s *Service) Samples(intervalID, windowID string) ([]sensor.Reading, error) {
	var out []sensor.Reading
	err := store.ReadLogLines(s.root.Join("env", "windows", intervalID, windowID+".jsonl"), func(line []byte) error {
		var r sensor.Reading
		if err := json.Unmarshal(line, &r); err != nil {
			return err
		}
		out = append(out, r)
		return nil
	})
	return out, err
}

func (s *Service) appendWindow(w Window) error {
	idx, err := s.Windows(w.IntervalID)
	if err != nil {
		return err
	}
	idx = append(idx, w)
	return store.WriteJSONAtomic(s.root.Join("env", "windows", w.IntervalID, "index.json"), idx)
}

func (s *Service) replaceWindow(w Window) error {
	idx, err := s.Windows(w.IntervalID)
	if err != nil {
		return err
	}
	for i := range idx {
		if idx[i].ID == w.ID {
			idx[i] = w
			break
		}
	}
	return store.WriteJSONAtomic(s.root.Join("env", "windows", w.IntervalID, "index.json"), idx)
}

func (s *Service) appendSample(w Window, r sensor.Reading) error {
	return store.AppendLog(s.root.Join("env", "windows", w.IntervalID, w.ID+".jsonl"), r)
}
