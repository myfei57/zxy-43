package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"substation/internal/device"
	"substation/internal/rule"
	"substation/internal/sensor"
	"substation/internal/store"
)

func blockDir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("blocked"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
}

func TestSbRuleActiveAfterVersionDurable(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := sensor.SystemClock{}
	svc := rule.New(root, clk, nil)
	r, err := svc.Create("高温联动", "temp>35", []rule.RuleAction{
		{DeviceID: "fan-1", Action: device.ActionStart},
	})
	if err != nil {
		t.Fatal(err)
	}
	blockDir(t, root.Join("rules", r.ID, "version-000002.json"))
	err = svc.Activate(r.ID, 2, "sha256:new-definition")
	if err == nil {
		t.Fatal("expected the version write to fail")
	}
	cur, err := svc.Get(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cur.Active {
		t.Fatalf("rule is active without a durable version: %s", cur.ID)
	}
	if _, err := store.LoadRuleVersion(root, r.ID); err == nil {
		t.Fatal("a durable version must not exist after the failed write")
	}
}
