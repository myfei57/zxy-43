package sfd

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"substation/internal/device"
	"substation/internal/door"
	"substation/internal/sensor"
	"substation/internal/store"
)

// ErrConfigMissing is returned when an interval has no SF6 configuration.
var ErrConfigMissing = errors.New("sfd config missing")

// DeviceController is the fan control surface used by the interlock.
type DeviceController interface {
	Execute(id string, action device.Action, note string) error
}

// Service owns SF6 monitoring, interlock and recovery for intervals.
type Service struct {
	root  *store.Root
	clk   sensor.Clock
	ctrl  DeviceController
	doors *door.Service
}

// New creates the SF6 service.
func New(root *store.Root, clk sensor.Clock, ctrl DeviceController, doors *door.Service) *Service {
	return &Service{root: root, clk: clk, ctrl: ctrl, doors: doors}
}

// Configure persists the interlock configuration of an interval.
func (s *Service) Configure(intervalID string, limit, band float64, fanDeviceID, doorID string) error {
	cfg := Config{
		IntervalID:   intervalID,
		Limit:        limit,
		RecoveryBand: band,
		FanDeviceID:  fanDeviceID,
		DoorID:       doorID,
	}
	return store.WriteJSONAtomic(s.root.Join("sfd", "config", intervalID+".json"), cfg)
}

// Evaluate processes a concentration reading and returns the new interlock
// state.
func (s *Service) Evaluate(intervalID string, concentration float64) (State, error) {
	cfg, err := s.config(intervalID)
	if err != nil {
		return State{}, ErrConfigMissing
	}
	st, err := s.State(intervalID)
	if err != nil {
		return State{}, err
	}
	st.Concentration = concentration
	if concentration >= cfg.Limit {
		return s.handleOverLimit(cfg, st, concentration)
	}
	if st.Interlock {
		st.Interlock = recovery(cfg, st, concentration)
		if !st.Interlock && s.ctrl != nil {
			if err := s.ctrl.Execute(cfg.FanDeviceID, device.ActionStop, "sf6-recovered"); err != nil {
				return st, err
			}
			st.FanOn = false
		}
	}
	st.UpdatedAt = s.clk.Now()
	if err := s.save(st); err != nil {
		return State{}, err
	}
	return st, nil
}

// State returns the persisted interlock state of an interval.
func (s *Service) State(intervalID string) (State, error) {
	var st State
	err := store.ReadJSON(s.root.Join("sfd", "state", intervalID+".json"), &st)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return State{IntervalID: intervalID}, nil
		}
		return State{}, err
	}
	return st, nil
}

// List returns the interlock state of every configured interval.
func (s *Service) List() ([]State, error) {
	dir := s.root.Join("sfd", "state")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []State
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var st State
		if err := store.ReadJSON(filepath.Join(dir, e.Name()), &st); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, nil
}

func (s *Service) config(intervalID string) (Config, error) {
	var cfg Config
	err := store.ReadJSON(s.root.Join("sfd", "config", intervalID+".json"), &cfg)
	return cfg, err
}

func (s *Service) save(st State) error {
	return store.WriteJSONAtomic(s.root.Join("sfd", "state", st.IntervalID+".json"), st)
}
