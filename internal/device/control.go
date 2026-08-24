package device

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"substation/internal/store"
)

// ErrDeviceUnavailable is returned when a device cannot accept commands.
var ErrDeviceUnavailable = errors.New("device unavailable")

// Execute issues a control command to a device. Fault and maintenance devices
// are rejected; every attempt is recorded in the command ledger with the
// global sequence number.
func (s *Service) Execute(id string, action Action, note string) error {
	d, err := s.Get(id)
	if err != nil {
		return err
	}
	if d.State == StateFault || d.State == StateMaintenance {
		return fmt.Errorf("%w: device %s is %s", ErrDeviceUnavailable, id, d.State)
	}
	seq, err := store.NextSequence(s.root, "sequence")
	if err != nil {
		return err
	}
	rec := CommandRecord{
		ID:         uuid.NewString(),
		DeviceID:   id,
		IntervalID: d.IntervalID,
		Action:     action,
		At:         s.clk.Now(),
		Seq:        seq,
		Success:    true,
		Note:       note,
	}
	if err := store.AppendLog(s.root.Join("devices", "commands.jsonl"), rec); err != nil {
		return err
	}
	d.Running = action == ActionStart
	d.UpdatedAt = s.clk.Now()
	return s.save(d)
}

// LastCommandSeq returns the sequence of the newest command for a device.
func (s *Service) LastCommandSeq(deviceID string) (int, error) {
	records, err := s.Commands(deviceID)
	if err != nil {
		return 0, err
	}
	if len(records) == 0 {
		return 0, nil
	}
	return records[len(records)-1].Seq, nil
}
