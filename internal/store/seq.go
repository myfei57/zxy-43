package store

import "errors"

// seqFile keeps a monotonically increasing counter shared by command,
// door-alarm, access and audit records so cross-component ordering is
// observable from the persisted ledgers.
type seqFile struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

// NextSequence reads the named counter, increments it and persists the new
// value. The returned sequence is stable across all writers sharing the root.
func NextSequence(root *Root, name string) (int, error) {
	path := root.Join("sequence", name+".json")
	var sf seqFile
	err := ReadJSON(path, &sf)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return 0, err
	}
	sf.Name = name
	sf.Value++
	if err := WriteJSONAtomic(path, sf); err != nil {
		return 0, err
	}
	return sf.Value, nil
}

// CurrentSequence returns the last issued value for name without advancing it.
func CurrentSequence(root *Root, name string) (int, error) {
	var sf seqFile
	err := ReadJSON(root.Join("sequence", name+".json"), &sf)
	if err != nil {
		return 0, err
	}
	return sf.Value, nil
}
