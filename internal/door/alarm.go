package door

import (
	"encoding/json"

	"github.com/google/uuid"

	"substation/internal/store"
)

// RaiseAlarm raises an interlock alarm against a door with the global
// sequence so the order relative to device commands is observable.
func (s *Service) RaiseAlarm(doorID, message string, value float64) error {
	seq, err := store.NextSequence(s.root, "sequence")
	if err != nil {
		return err
	}
	al := DoorAlarm{
		ID:      uuid.NewString(),
		DoorID:  doorID,
		Message: message,
		Value:   value,
		At:      s.clk.Now(),
		Seq:     seq,
	}
	return store.AppendLog(s.root.Join("doors", "alarms.jsonl"), al)
}

// AlarmRecords returns the interlock alarms raised for a door.
func (s *Service) AlarmRecords(doorID string) ([]DoorAlarm, error) {
	var out []DoorAlarm
	err := store.ReadLogLines(s.root.Join("doors", "alarms.jsonl"), func(line []byte) error {
		var al DoorAlarm
		if err := json.Unmarshal(line, &al); err != nil {
			return err
		}
		if al.DoorID == doorID {
			out = append(out, al)
		}
		return nil
	})
	return out, err
}
