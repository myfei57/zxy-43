package alarm

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"substation/internal/sensor"
	"substation/internal/store"
)

// DefaultEscalationWindow is the window used when an alarm is raised from the
// environment verdict chain.
const DefaultEscalationWindow = 10 * time.Minute

// ErrAlarmNotFound is returned when an alarm record is missing.
var ErrAlarmNotFound = errors.New("alarm not found")

// Service owns the alarm ledger and lifecycle transitions.
type Service struct {
	root *store.Root
	clk  sensor.Clock
}

// New creates the alarm service.
func New(root *store.Root, clk sensor.Clock) *Service {
	return &Service{root: root, clk: clk}
}

// Raise opens a new alarm for a sensor.
func (s *Service) Raise(intervalID, sensorID string, value float64, window time.Duration) (Alarm, error) {
	a := Alarm{
		ID:         uuid.NewString(),
		IntervalID: intervalID,
		SensorID:   sensorID,
		Level:      "warning",
		State:      StateOpen,
		Value:      value,
		Window:     window,
		RaisedAt:   s.clk.Now(),
	}
	if err := s.save(a); err != nil {
		return Alarm{}, err
	}
	return a, nil
}

// Get returns one alarm.
func (s *Service) Get(id string) (Alarm, error) {
	var a Alarm
	err := store.ReadJSON(s.root.Join("alarms", id+".json"), &a)
	if err != nil {
		return Alarm{}, ErrAlarmNotFound
	}
	return a, nil
}

// List returns alarms optionally filtered by interval.
func (s *Service) List(intervalID string) ([]Alarm, error) {
	dir := s.root.Join("alarms")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Alarm
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var a Alarm
		if err := store.ReadJSON(filepath.Join(dir, e.Name()), &a); err != nil {
			return nil, err
		}
		if intervalID == "" || a.IntervalID == intervalID {
			out = append(out, a)
		}
	}
	return out, nil
}

// Confirm marks an open or escalated alarm as confirmed.
func (s *Service) Confirm(id string) error {
	a, err := s.Get(id)
	if err != nil {
		return err
	}
	if a.State != StateOpen && a.State != StateEscalated {
		return errors.New("alarm is not open")
	}
	a.State = StateConfirmed
	a.ConfirmedAt = s.clk.Now()
	return s.save(a)
}

func (s *Service) save(a Alarm) error {
	return store.WriteJSONAtomic(s.root.Join("alarms", a.ID+".json"), a)
}
