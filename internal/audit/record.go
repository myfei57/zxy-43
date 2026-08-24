package audit

import (
	"github.com/google/uuid"

	"substation/internal/store"
)

// Record appends one audit event with the global sequence number.
func (s *Service) Record(typ, entityID, message string, success bool) (Event, error) {
	seq, err := store.NextSequence(s.root, "sequence")
	if err != nil {
		return Event{}, err
	}
	ev := Event{
		ID:       uuid.NewString(),
		Type:     typ,
		EntityID: entityID,
		Message:  message,
		Success:  success,
		At:       s.clk.Now(),
		Seq:      seq,
	}
	if err := store.AppendLog(s.root.Join("audit", "events.jsonl"), ev); err != nil {
		return Event{}, err
	}
	return ev, nil
}
