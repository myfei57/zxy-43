package sensor

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"substation/internal/store"
)

// ErrSensorNotFound is returned when a sensor record is missing.
var ErrSensorNotFound = errors.New("sensor not found")

// ErrSensorOffline is returned when sampling an offline sensor.
var ErrSensorOffline = errors.New("sensor offline")

// Service manages sensors and their sampling sessions.
type Service struct {
	root     *store.Root
	clk      Clock
	sessions *SessionManager
}

// New creates the sensor service.
func New(root *store.Root, clk Clock) *Service {
	return &Service{root: root, clk: clk, sessions: NewSessions(root, clk)}
}

// Sessions exposes the session manager used by collectors.
func (s *Service) Sessions() *SessionManager {
	return s.sessions
}

// Register adds a sensor and opens its initial session.
func (s *Service) Register(intervalID string, kind SensorKind, name string) (Sensor, error) {
	sen := Sensor{
		ID:         uuid.NewString(),
		IntervalID: intervalID,
		Kind:       kind,
		Name:       name,
		State:      SensorOnline,
		UpdatedAt:  s.clk.Now(),
	}
	sess, err := s.sessions.Open(sen.ID, intervalID)
	if err != nil {
		return Sensor{}, err
	}
	sen.SessionID = sess.ID
	if err := s.save(sen); err != nil {
		return Sensor{}, err
	}
	return sen, nil
}

// SetState changes connectivity and closes the session when going offline.
func (s *Service) SetState(id string, st SensorState) error {
	sen, err := s.Get(id)
	if err != nil {
		return err
	}
	if st == SensorOffline && sen.State == SensorOnline {
		if err := s.sessions.Close(id); err != nil {
			return err
		}
	}
	sen.State = st
	sen.UpdatedAt = s.clk.Now()
	return s.save(sen)
}

// Restart closes the old session and opens a new one.
func (s *Service) Restart(id string) (Session, error) {
	sen, err := s.Get(id)
	if err != nil {
		return Session{}, err
	}
	sess, err := s.sessions.Open(sen.ID, sen.IntervalID)
	if err != nil {
		return Session{}, err
	}
	sen.SessionID = sess.ID
	sen.State = SensorOnline
	sen.UpdatedAt = s.clk.Now()
	if err := s.save(sen); err != nil {
		return Session{}, err
	}
	return sess, nil
}

// Get returns one sensor.
func (s *Service) Get(id string) (Sensor, error) {
	var sen Sensor
	err := store.ReadJSON(s.root.Join("sensors", id+".json"), &sen)
	if err != nil {
		return Sensor{}, ErrSensorNotFound
	}
	return sen, nil
}

// List returns sensors optionally filtered by interval.
func (s *Service) List(intervalID string) ([]Sensor, error) {
	dir := s.root.Join("sensors")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Sensor
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var sen Sensor
		if err := store.ReadJSON(filepath.Join(dir, e.Name()), &sen); err != nil {
			return nil, err
		}
		if intervalID == "" || sen.IntervalID == intervalID {
			out = append(out, sen)
		}
	}
	return out, nil
}

// OnlineSensors returns sensors in online state for an interval.
func (s *Service) OnlineSensors(intervalID string) ([]Sensor, error) {
	all, err := s.List(intervalID)
	if err != nil {
		return nil, err
	}
	var out []Sensor
	for _, sen := range all {
		if sen.State == SensorOnline {
			out = append(out, sen)
		}
	}
	return out, nil
}

func (s *Service) save(sen Sensor) error {
	return store.WriteJSONAtomic(s.root.Join("sensors", sen.ID+".json"), sen)
}
