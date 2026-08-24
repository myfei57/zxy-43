package alarm

import (
	"substation/internal/sensor"
)

// Evaluate reconciles the open alarm for a sensor with the hysteresis
// verdict. A high verdict raises a new alarm when none is open; a low verdict
// clears every open alarm of the sensor.
func (s *Service) Evaluate(r sensor.Reading, high bool) error {
	open, err := s.openAlarm(r.SensorID)
	if err != nil {
		return err
	}
	if high {
		if open == nil {
			_, err := s.Raise(r.IntervalID, r.SensorID, r.Value, DefaultEscalationWindow)
			return err
		}
		return nil
	}
	if open != nil {
		open.State = StateCleared
		open.ClearedAt = s.clk.Now()
		return s.save(*open)
	}
	return nil
}

func (s *Service) openAlarm(sensorID string) (*Alarm, error) {
	all, err := s.List("")
	if err != nil {
		return nil, err
	}
	for i := len(all) - 1; i >= 0; i-- {
		if all[i].SensorID == sensorID && all[i].State == StateOpen {
			return &all[i], nil
		}
	}
	return nil, nil
}
