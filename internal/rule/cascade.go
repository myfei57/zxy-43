package rule

import (
	"github.com/google/uuid"

	"substation/internal/store"
)

// Fire executes the cascade of a rule: every device in the action list is
// commanded even when an earlier device fails, so one faulty device never
// truncates the remaining sequence.
func (s *Service) Fire(id string) ([]FireResult, error) {
	r, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if !r.Enabled {
		return nil, ErrRuleDisabled
	}
	if s.ctrl == nil {
		return nil, ErrControllerMissing
	}
	results := make([]FireResult, 0, len(r.Actions))
	deviceIDs := make([]string, 0, len(r.Actions))
	for _, act := range r.Actions {
		deviceIDs = append(deviceIDs, act.DeviceID)
		res := FireResult{DeviceID: act.DeviceID, Action: act.Action}
		if err := s.ctrl.Execute(act.DeviceID, act.Action, "linkage:"+id); err != nil {
			res.Err = err.Error()
		}
		results = append(results, res)
	}
	fire := FireRecord{
		ID:        uuid.NewString(),
		RuleID:    id,
		DeviceIDs: deviceIDs,
		At:        s.clk.Now(),
		Results:   results,
	}
	if err := store.AppendLog(s.root.Join("rules", "fires", id+".jsonl"), fire); err != nil {
		return nil, err
	}
	return results, nil
}
