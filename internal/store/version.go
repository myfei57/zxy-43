package store

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// RuleVersion is the durable definition marker of a linkage rule version.
type RuleVersion struct {
	RuleID      string    `json:"rule_id"`
	Version     int       `json:"version"`
	PayloadSHA  string    `json:"payload_sha"`
	PublishedAt time.Time `json:"published_at"`
}

// SaveRuleVersion durably writes the version file first and only then moves
// the current pointer, so an active rule always has a persisted definition.
func SaveRuleVersion(root *Root, v RuleVersion) error {
	dir := root.Join("rules", v.RuleID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	versionPath := filepath.Join(dir, fmt.Sprintf("version-%06d.json", v.Version))
	if err := WriteJSONAtomic(versionPath, v); err != nil {
		return err
	}
	return WriteJSONAtomic(filepath.Join(dir, "current.json"), v)
}

// LoadRuleVersion reads the current durable definition of a rule.
func LoadRuleVersion(root *Root, ruleID string) (RuleVersion, error) {
	var v RuleVersion
	err := ReadJSON(root.Join("rules", ruleID, "current.json"), &v)
	return v, err
}

// CurrentRuleVersion returns the version number of the durable definition.
func CurrentRuleVersion(root *Root, ruleID string) (int, error) {
	v, err := LoadRuleVersion(root, ruleID)
	if err != nil {
		return 0, err
	}
	return v.Version, nil
}
