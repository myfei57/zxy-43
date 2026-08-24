package ns

import "substation/internal/store"

// ErrNotFound is returned when a namespace record is missing.
var ErrNotFound = store.ErrNotFound

// GetStation returns one station.
func (r *Registry) GetStation(id string) (Station, error) {
	var st Station
	err := store.ReadJSON(r.root.Join("ns", "stations", id+".json"), &st)
	if err != nil {
		return Station{}, ErrNotFound
	}
	return st, nil
}

// GetInterval returns one interval.
func (r *Registry) GetInterval(id string) (Interval, error) {
	var iv Interval
	err := store.ReadJSON(r.root.Join("ns", "intervals", id+".json"), &iv)
	if err != nil {
		return Interval{}, ErrNotFound
	}
	return iv, nil
}

// Lookup resolves an interval together with its owning station.
func (r *Registry) Lookup(intervalID string) (Station, Interval, error) {
	iv, err := r.GetInterval(intervalID)
	if err != nil {
		return Station{}, Interval{}, err
	}
	st, err := r.GetStation(iv.StationID)
	if err != nil {
		return Station{}, Interval{}, err
	}
	return st, iv, nil
}
