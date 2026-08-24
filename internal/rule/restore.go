package rule

import (
	"substation/internal/device"
)

// Restore stops exactly the devices that the latest fire of the rule
// involved. The restore scope comes from the durable fire trace, not from the
// current rule definition.
func (s *Service) Restore(id string) ([]FireResult, error) {
	r, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if s.ctrl == nil {
		return nil, ErrControllerMissing
	}
	ids := make([]string, 0, len(r.Actions))
	for _, act := range r.Actions {
		ids = append(ids, act.DeviceID)
	}
	devices, err := s.ctrl.InvolvedDevices(ids)
	if err != nil {
		return nil, err
	}
	results := make([]FireResult, 0, len(devices))
	for _, d := range devices {
		res := FireResult{DeviceID: d.ID, Action: device.ActionStop}
		if err := s.ctrl.Execute(d.ID, device.ActionStop, "linkage-restore:"+id); err != nil {
			res.Err = err.Error()
		}
		results = append(results, res)
	}
	return results, nil
}
