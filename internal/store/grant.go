package store

import (
	"encoding/json"
	"time"
)

// GrantKind discriminates permanent and temporary door grants.
type GrantKind string

const (
	GrantPermanent GrantKind = "permanent"
	GrantTemporary GrantKind = "temporary"
)

// DoorGrant is an authorization entry for one door and subject.
type DoorGrant struct {
	ID         string    `json:"id"`
	DoorID     string    `json:"door_id"`
	SubjectID  string    `json:"subject_id"`
	Kind       GrantKind `json:"kind"`
	Priority   int       `json:"priority"`
	ValidFrom  time.Time `json:"valid_from"`
	ValidUntil time.Time `json:"valid_until"`
	Active     bool      `json:"active"`
}

// SaveGrant persists a grant by appending it to the door grant ledger.
func SaveGrant(root *Root, g DoorGrant) error {
	return AppendLog(root.Join("doors", "grants.jsonl"), g)
}

// ListGrants returns every grant recorded for a door.
func ListGrants(root *Root, doorID string) ([]DoorGrant, error) {
	var out []DoorGrant
	err := ReadLogLines(root.Join("doors", "grants.jsonl"), func(line []byte) error {
		var g DoorGrant
		if err := json.Unmarshal(line, &g); err != nil {
			return err
		}
		if g.DoorID == doorID {
			out = append(out, g)
		}
		return nil
	})
	return out, err
}

// LoadGrants returns every grant across all doors.
func LoadGrants(root *Root) ([]DoorGrant, error) {
	var out []DoorGrant
	err := ReadLogLines(root.Join("doors", "grants.jsonl"), func(line []byte) error {
		var g DoorGrant
		if err := json.Unmarshal(line, &g); err != nil {
			return err
		}
		out = append(out, g)
		return nil
	})
	return out, err
}
