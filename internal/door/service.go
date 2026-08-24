package door

import (
	"encoding/json"
	"errors"

	"github.com/google/uuid"

	"substation/internal/audit"
	"substation/internal/sensor"
	"substation/internal/store"
)

// ErrDoorNotFound is returned when a door is not registered.
var ErrDoorNotFound = errors.New("door not found")

// ErrAccessDenied is returned when no valid grant covers the requester.
var ErrAccessDenied = errors.New("access denied")

// Service owns door registration, authorization and access recording.
type Service struct {
	root   *store.Root
	clk    sensor.Clock
	audits *audit.Service
}

// New creates the door service.
func New(root *store.Root, clk sensor.Clock, audits *audit.Service) *Service {
	return &Service{root: root, clk: clk, audits: audits}
}

// Register adds a door.
func (s *Service) Register(name, intervalID string) (Door, error) {
	d := Door{ID: uuid.NewString(), Name: name, IntervalID: intervalID}
	var doors []Door
	err := store.ReadJSON(s.root.Join("doors", "doors.json"), &doors)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return Door{}, err
	}
	doors = append(doors, d)
	if err := store.WriteJSONAtomic(s.root.Join("doors", "doors.json"), doors); err != nil {
		return Door{}, err
	}
	return d, nil
}

// List returns all doors.
func (s *Service) List() ([]Door, error) {
	var doors []Door
	err := store.ReadJSON(s.root.Join("doors", "doors.json"), &doors)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return doors, nil
}

// Get returns one door.
func (s *Service) Get(id string) (Door, error) {
	doors, err := s.List()
	if err != nil {
		return Door{}, err
	}
	for _, d := range doors {
		if d.ID == id {
			return d, nil
		}
	}
	return Door{}, ErrDoorNotFound
}

// Request resolves the highest valid grant for the subject and records the
// access attempt in the audit ledger.
func (s *Service) Request(doorID, subjectID string) (Decision, error) {
	if _, err := s.Get(doorID); err != nil {
		return Decision{}, err
	}
	grants, err := store.ListGrants(s.root, doorID)
	if err != nil {
		return Decision{}, err
	}
	g, ok := ResolveGrants(grants, s.clk.Now())
	decision := Decision{DoorID: doorID, SubjectID: subjectID, At: s.clk.Now()}
	switch {
	case !ok:
		decision.Reason = "no valid grant"
	case g.SubjectID != subjectID:
		decision.Reason = "grant belongs to " + g.SubjectID
	default:
		decision.Allowed = true
		decision.GrantID = g.ID
		decision.Reason = "granted"
	}
	if err := s.recordAccess(decision); err != nil {
		return Decision{}, err
	}
	_, _ = s.audits.Record("door.request", doorID, decision.Reason, decision.Allowed)
	if !decision.Allowed {
		return decision, ErrAccessDenied
	}
	return decision, nil
}

// Unlock opens a door after a successful authorization.
func (s *Service) Unlock(doorID, subjectID string) (Decision, error) {
	decision, err := s.Request(doorID, subjectID)
	if err != nil {
		return decision, err
	}
	_, _ = s.audits.Record("door.unlock", doorID, "door unlocked", true)
	return decision, nil
}

// AccessRecords returns the persisted access attempts of a door.
func (s *Service) AccessRecords(doorID string) ([]AccessRecord, error) {
	var out []AccessRecord
	err := store.ReadLogLines(s.root.Join("doors", "access.jsonl"), func(line []byte) error {
		var rec AccessRecord
		if err := json.Unmarshal(line, &rec); err != nil {
			return err
		}
		if rec.DoorID == doorID {
			out = append(out, rec)
		}
		return nil
	})
	return out, err
}

func (s *Service) recordAccess(d Decision) error {
	seq, err := store.NextSequence(s.root, "sequence")
	if err != nil {
		return err
	}
	rec := AccessRecord{
		ID:        uuid.NewString(),
		DoorID:    d.DoorID,
		SubjectID: d.SubjectID,
		Allowed:   d.Allowed,
		At:        d.At,
		Seq:       seq,
	}
	return store.AppendLog(s.root.Join("doors", "access.jsonl"), rec)
}
