package rule

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"substation/internal/device"
	"substation/internal/sensor"
	"substation/internal/store"
)

// ErrRuleNotFound is returned when a rule record is missing.
var ErrRuleNotFound = errors.New("rule not found")

// ErrVersionBehind is returned when activating an older version.
var ErrVersionBehind = errors.New("rule version must advance")

// ErrRuleDisabled is returned when firing a disabled rule.
var ErrRuleDisabled = errors.New("rule disabled")

// ErrControllerMissing is returned when the device controller is not wired.
var ErrControllerMissing = errors.New("device controller missing")

// ErrNoFire is returned when a rule has no fire trace yet.
var ErrNoFire = errors.New("rule has no fire trace")

// DeviceController is the device surface used by cascade and restore.
type DeviceController interface {
	Execute(id string, action device.Action, note string) error
	InvolvedDevices(ids []string) ([]device.Device, error)
}

// Service owns linkage rules, versions and fire/restore traces.
type Service struct {
	root *store.Root
	clk  sensor.Clock
	ctrl DeviceController
}

// New creates the rule service.
func New(root *store.Root, clk sensor.Clock, ctrl DeviceController) *Service {
	return &Service{root: root, clk: clk, ctrl: ctrl}
}

// Create registers a new rule definition.
func (s *Service) Create(name, trigger string, actions []RuleAction) (Rule, error) {
	r := Rule{
		ID:        uuid.NewString(),
		Name:      name,
		Trigger:   trigger,
		Version:   0,
		Active:    false,
		Enabled:   true,
		Actions:   actions,
		UpdatedAt: s.clk.Now(),
	}
	if err := s.save(r); err != nil {
		return Rule{}, err
	}
	return r, nil
}

// Update replaces the cascade actions of a rule definition.
func (s *Service) Update(id string, actions []RuleAction) (Rule, error) {
	r, err := s.Get(id)
	if err != nil {
		return Rule{}, err
	}
	r.Actions = actions
	r.UpdatedAt = s.clk.Now()
	if err := s.save(r); err != nil {
		return Rule{}, err
	}
	return r, nil
}

// Get returns one rule.
func (s *Service) Get(id string) (Rule, error) {
	var r Rule
	err := store.ReadJSON(s.root.Join("rules", id+".json"), &r)
	if err != nil {
		return Rule{}, ErrRuleNotFound
	}
	return r, nil
}

// List returns all rules.
func (s *Service) List() ([]Rule, error) {
	dir := s.root.Join("rules")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Rule
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var r Rule
		if err := store.ReadJSON(filepath.Join(dir, e.Name()), &r); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// latestFire returns the newest fire trace of a rule.
func (s *Service) latestFire(id string) (FireRecord, error) {
	var out []FireRecord
	err := store.ReadLogLines(s.root.Join("rules", "fires", id+".jsonl"), func(line []byte) error {
		var f FireRecord
		if err := json.Unmarshal(line, &f); err != nil {
			return err
		}
		out = append(out, f)
		return nil
	})
	if err != nil {
		return FireRecord{}, err
	}
	if len(out) == 0 {
		return FireRecord{}, ErrNoFire
	}
	return out[len(out)-1], nil
}

func (s *Service) save(r Rule) error {
	return store.WriteJSONAtomic(s.root.Join("rules", r.ID+".json"), r)
}
