package ns

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"substation/internal/sensor"
	"substation/internal/store"
)

// Registry owns stations and intervals.
type Registry struct {
	root *store.Root
	clk  sensor.Clock
}

// NewRegistry creates the namespace registry.
func NewRegistry(root *store.Root, clk sensor.Clock) *Registry {
	return &Registry{root: root, clk: clk}
}

// RegisterStation adds a station.
func (r *Registry) RegisterStation(name, area string) (Station, error) {
	st := Station{ID: uuid.NewString(), Name: name, Area: area, CreatedAt: r.clk.Now()}
	return st, r.saveStation(st)
}

// RegisterInterval adds an interval under a station.
func (r *Registry) RegisterInterval(stationID, code, name, zone string) (Interval, error) {
	iv := Interval{ID: uuid.NewString(), StationID: stationID, Code: code, Name: name, Zone: zone}
	return iv, r.saveInterval(iv)
}

// ListStations returns all stations.
func (r *Registry) ListStations() ([]Station, error) {
	dir, err := r.root.Dir("ns", "stations")
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []Station
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var st Station
		if err := store.ReadJSON(filepath.Join(dir, e.Name()), &st); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, nil
}

// ListIntervals returns all intervals.
func (r *Registry) ListIntervals() ([]Interval, error) {
	dir, err := r.root.Dir("ns", "intervals")
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []Interval
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var iv Interval
		if err := store.ReadJSON(filepath.Join(dir, e.Name()), &iv); err != nil {
			return nil, err
		}
		out = append(out, iv)
	}
	return out, nil
}

func (r *Registry) saveStation(st Station) error {
	return store.WriteJSONAtomic(r.root.Join("ns", "stations", st.ID+".json"), st)
}

func (r *Registry) saveInterval(iv Interval) error {
	return store.WriteJSONAtomic(r.root.Join("ns", "intervals", iv.ID+".json"), iv)
}
