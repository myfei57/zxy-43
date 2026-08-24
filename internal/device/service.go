package device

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

// ErrDeviceNotFound is returned when a device record is missing.
var ErrDeviceNotFound = errors.New("device not found")

// Service owns the auxiliary device registry and command execution.
type Service struct {
	root *store.Root
	clk  sensor.Clock
}

// New creates the device service.
func New(root *store.Root, clk sensor.Clock) *Service {
	return &Service{root: root, clk: clk}
}

// Register adds an auxiliary device to an interval.
func (s *Service) Register(stationID, intervalID string, kind DeviceKind, name, boundSensor string) (Device, error) {
	d := Device{
		ID:            uuid.NewString(),
		StationID:     stationID,
		IntervalID:    intervalID,
		Kind:          kind,
		Name:          name,
		State:         StateNormal,
		Running:       false,
		BoundSensorID: boundSensor,
		UpdatedAt:     s.clk.Now(),
	}
	if err := s.save(d); err != nil {
		return Device{}, err
	}
	return d, nil
}

// SetState moves a device between lifecycle states.
func (s *Service) SetState(id string, to DeviceState) error {
	d, err := s.Get(id)
	if err != nil {
		return err
	}
	if !CanTransition(d.State, to) {
		return errors.New("invalid device state transition: " + string(d.State) + " -> " + string(to))
	}
	d.State = to
	d.UpdatedAt = s.clk.Now()
	return s.save(d)
}

// Get returns one device.
func (s *Service) Get(id string) (Device, error) {
	var d Device
	err := store.ReadJSON(s.root.Join("devices", id+".json"), &d)
	if err != nil {
		return Device{}, ErrDeviceNotFound
	}
	return d, nil
}

// List returns devices optionally filtered by interval.
func (s *Service) List(intervalID string) ([]Device, error) {
	dir := s.root.Join("devices")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Device
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var d Device
		if err := store.ReadJSON(filepath.Join(dir, e.Name()), &d); err != nil {
			return nil, err
		}
		if intervalID == "" || d.IntervalID == intervalID {
			out = append(out, d)
		}
	}
	return out, nil
}

// Commands returns the command trace of one device.
func (s *Service) Commands(deviceID string) ([]CommandRecord, error) {
	var out []CommandRecord
	err := store.ReadLogLines(s.root.Join("devices", "commands.jsonl"), func(line []byte) error {
		var rec CommandRecord
		if err := json.Unmarshal(line, &rec); err != nil {
			return err
		}
		if rec.DeviceID == deviceID {
			out = append(out, rec)
		}
		return nil
	})
	return out, err
}

func (s *Service) save(d Device) error {
	return store.WriteJSONAtomic(s.root.Join("devices", d.ID+".json"), d)
}
