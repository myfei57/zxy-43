package sensor

import (
	"encoding/json"
	"errors"

	"github.com/google/uuid"

	"substation/internal/store"
)

// ErrNoSession is returned when a sensor has no active session.
var ErrNoSession = errors.New("no active sensor session")

// SessionManager owns the sensor session lifecycle.
type SessionManager struct {
	root *store.Root
	clk  Clock
}

// NewSessions creates a session manager rooted at root.
func NewSessions(root *store.Root, clk Clock) *SessionManager {
	return &SessionManager{root: root, clk: clk}
}

// Open closes any active session and opens a fresh one for the sensor.
func (m *SessionManager) Open(sensorID, intervalID string) (Session, error) {
	now := m.clk.Now()
	cur, err := m.CurrentSession(sensorID)
	if err == nil {
		cur.Active = false
		cur.ClosedAt = now
		if err := m.save(cur); err != nil {
			return Session{}, err
		}
	}
	s := Session{
		ID:         uuid.NewString(),
		SensorID:   sensorID,
		IntervalID: intervalID,
		OpenedAt:   now,
		Active:     true,
	}
	if err := m.save(s); err != nil {
		return Session{}, err
	}
	return s, nil
}

// Close terminates the active session of a sensor.
func (m *SessionManager) Close(sensorID string) error {
	cur, err := m.CurrentSession(sensorID)
	if err != nil {
		if errors.Is(err, ErrNoSession) {
			return nil
		}
		return err
	}
	cur.Active = false
	cur.ClosedAt = m.clk.Now()
	return m.save(cur)
}

// CurrentSession returns the newest active session for the sensor.
func (m *SessionManager) CurrentSession(sensorID string) (Session, error) {
	sessions, err := m.all(sensorID)
	if err != nil {
		return Session{}, err
	}
	for i := len(sessions) - 1; i >= 0; i-- {
		if sessions[i].Active {
			return sessions[i], nil
		}
	}
	return Session{}, ErrNoSession
}

// ListSessions returns the session history of a sensor.
func (m *SessionManager) ListSessions(sensorID string) ([]Session, error) {
	return m.all(sensorID)
}

func (m *SessionManager) all(sensorID string) ([]Session, error) {
	var out []Session
	err := store.ReadLogLines(m.root.Join("sensors", "sessions", sensorID+".jsonl"), func(line []byte) error {
		var s Session
		if err := json.Unmarshal(line, &s); err != nil {
			return err
		}
		out = append(out, s)
		return nil
	})
	return out, err
}

func (m *SessionManager) save(s Session) error {
	return store.AppendLog(m.root.Join("sensors", "sessions", s.SensorID+".jsonl"), s)
}
