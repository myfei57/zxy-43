package audit

import (
	"encoding/json"

	"substation/internal/sensor"
	"substation/internal/store"
)

// Service persists the operation audit ledger.
type Service struct {
	root *store.Root
	clk  sensor.Clock
}

// New creates the audit service.
func New(root *store.Root, clk sensor.Clock) *Service {
	return &Service{root: root, clk: clk}
}

// List returns the newest audit events, at most limit.
func (s *Service) List(limit int) ([]Event, error) {
	var out []Event
	err := store.ReadLogLines(s.root.Join("audit", "events.jsonl"), func(line []byte) error {
		var ev Event
		if err := json.Unmarshal(line, &ev); err != nil {
			return err
		}
		out = append(out, ev)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out, nil
}
