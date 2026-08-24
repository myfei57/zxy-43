package patrol

import (
	"github.com/google/uuid"

	"substation/internal/store"
)

// Result is one inspection finding reported at patrol end.
type Result struct {
	DeviceID string `json:"device_id"`
	Result   string `json:"result"`
}

// End closes an inspection round and writes its findings. A second end or any
// later finding is rejected so old events are never replayed into the ledger.
func (s *Service) End(patrolID string, results []Result) (Patrol, error) {
	p, err := s.getPatrol(patrolID)
	if err != nil {
		return Patrol{}, err
	}
	if p.Status != "running" {
		return Patrol{}, ErrPatrolEnded
	}
	p.Status = "ended"
	p.EndedAt = s.clk.Now()
	if err := s.savePatrol(p); err != nil {
		return Patrol{}, err
	}
	for _, res := range results {
		seq, err := store.NextSequence(s.root, "sequence")
		if err != nil {
			return Patrol{}, err
		}
		rec := Record{
			ID:         uuid.NewString(),
			PatrolID:   patrolID,
			IntervalID: p.IntervalID,
			DeviceID:   res.DeviceID,
			Result:     res.Result,
			At:         s.clk.Now(),
			Replayed:   false,
			Seq:        seq,
		}
		if err := store.AppendLog(s.root.Join("patrols", "records.jsonl"), rec); err != nil {
			return Patrol{}, err
		}
	}
	return p, nil
}
