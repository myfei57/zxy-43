package verifycase

import (
	"testing"

	"substation/internal/device"
	"substation/internal/rule"
	"substation/internal/sensor"
	"substation/internal/store"
)

func TestSbRestoreCoversInvolvedDevices(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := sensor.SystemClock{}
	dev := device.New(root, clk)
	a, err := dev.Register("st-1", "iv-1", device.KindFan, "风机A", "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := dev.Register("st-1", "iv-1", device.KindFan, "风机B", "")
	if err != nil {
		t.Fatal(err)
	}
	c, err := dev.Register("st-1", "iv-1", device.KindPump, "水泵C", "")
	if err != nil {
		t.Fatal(err)
	}
	svc := rule.New(root, clk, dev)
	r, err := svc.Create("温度联动", "temp>35", []rule.RuleAction{
		{DeviceID: a.ID, Action: device.ActionStart},
		{DeviceID: b.ID, Action: device.ActionStart},
		{DeviceID: c.ID, Action: device.ActionStart},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Activate(r.ID, 1, "sha"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Fire(r.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Update(r.ID, []rule.RuleAction{{DeviceID: a.ID, Action: device.ActionStart}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Restore(r.ID); err != nil {
		t.Fatal(err)
	}
	for _, d := range []device.Device{a, b, c} {
		cur, err := dev.Get(d.ID)
		if err != nil {
			t.Fatal(err)
		}
		if cur.Running {
			t.Fatalf("device %s was not stopped by the restore pass", d.ID)
		}
	}
}
