package sensor

import (
	"encoding/json"

	"github.com/google/uuid"

	"substation/internal/store"
)

// Sample captures one reading from a sensor using the live clock and appends
// it to the sample ledger. The reading is the input for the environment
// window rollover downstream.
func (s *Service) Sample(id string, value float64) (Reading, error) {
	sen, err := s.Get(id)
	if err != nil {
		return Reading{}, err
	}
	if sen.State != SensorOnline {
		return Reading{}, ErrSensorOffline
	}
	r := Reading{
		ID:         uuid.NewString(),
		SensorID:   id,
		SessionID:  sen.SessionID,
		IntervalID: sen.IntervalID,
		Kind:       sen.Kind,
		At:         s.clk.Now(),
		Value:      value,
	}
	if err := store.AppendLog(s.root.Join("samples", id+".jsonl"), r); err != nil {
		return Reading{}, err
	}
	return r, nil
}

// Readings returns the persisted samples of a sensor.
func (s *Service) Readings(sensorID string) ([]Reading, error) {
	var out []Reading
	err := store.ReadLogLines(s.root.Join("samples", sensorID+".jsonl"), func(line []byte) error {
		var r Reading
		if err := json.Unmarshal(line, &r); err != nil {
			return err
		}
		out = append(out, r)
		return nil
	})
	return out, err
}
