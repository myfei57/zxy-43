package patrol

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"substation/internal/sensor"
	"substation/internal/store"
)

// ErrPatrolNotFound is returned when a patrol record is missing.
var ErrPatrolNotFound = errors.New("patrol not found")

// ErrPatrolEnded is returned when findings arrive after the round ended.
var ErrPatrolEnded = errors.New("patrol already ended")

// Service owns inspection rounds and their finding records.
type Service struct {
	root *store.Root
	clk  sensor.Clock
}

// New creates the patrol service.
func New(root *store.Root, clk sensor.Clock) *Service {
	return &Service{root: root, clk: clk}
}

// Start opens a new inspection round.
func (s *Service) Start(intervalID string) (Patrol, error) {
	p := Patrol{
		ID:         uuid.NewString(),
		IntervalID: intervalID,
		StartedAt:  s.clk.Now(),
		Status:     "running",
	}
	if err := s.savePatrol(p); err != nil {
		return Patrol{}, err
	}
	return p, nil
}

// Patrols returns all inspection rounds.
func (s *Service) Patrols() ([]Patrol, error) {
	dir := s.root.Join("patrols")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Patrol
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var p Patrol
		if err := store.ReadJSON(filepath.Join(dir, e.Name()), &p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// List returns the findings of an interval.
func (s *Service) List(intervalID string) ([]Record, error) {
	var out []Record
	err := store.ReadLogLines(s.root.Join("patrols", "records.jsonl"), func(line []byte) error {
		var rec Record
		if err := json.Unmarshal(line, &rec); err != nil {
			return err
		}
		if intervalID == "" || rec.IntervalID == intervalID {
			out = append(out, rec)
		}
		return nil
	})
	return out, err
}

func (s *Service) savePatrol(p Patrol) error {
	return store.WriteJSONAtomic(s.root.Join("patrols", p.ID+".json"), p)
}

func (s *Service) getPatrol(id string) (Patrol, error) {
	var p Patrol
	err := store.ReadJSON(s.root.Join("patrols", id+".json"), &p)
	if err != nil {
		return Patrol{}, ErrPatrolNotFound
	}
	return p, nil
}
