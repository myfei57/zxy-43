package verifycase

import (
	"testing"

	"substation/internal/device"
	"substation/internal/rule"
	"substation/internal/sensor"
	"substation/internal/store"
)

func TestSbCascadeContinuesAfterDeviceFailure(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := sensor.SystemClock{}
	dev := device.New(root, clk)
	fan1, err := dev.Register("st-1", "iv-1", device.KindFan, "1号风机", "")
	if err != nil {
		t.Fatal(err)
	}
	pump, err := dev.Register("st-1", "iv-1", device.KindPump, "消防水泵", "")
	if err != nil {
		t.Fatal(err)
	}
	fan3, err := dev.Register("st-1", "iv-1", device.KindFan, "备风机", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := dev.SetState(fan1.ID, device.StateMaintenance); err != nil {
		t.Fatal(err)
	}
	svc := rule.New(root, clk, dev)
	r, err := svc.Create("温度级联", "temp>35", []rule.RuleAction{
		{DeviceID: fan1.ID, Action: device.ActionStart},
		{DeviceID: pump.ID, Action: device.ActionStart},
		{DeviceID: fan3.ID, Action: device.ActionStart},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Activate(r.ID, 1, "sha"); err != nil {
		t.Fatal(err)
	}
	results, err := svc.Fire(r.ID)
	if err != nil {
		t.Fatalf("cascade must not abort on one device failure: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 cascade steps, got %d", len(results))
	}
	p, err := dev.Get(pump.ID)
	if err != nil {
		t.Fatal(err)
	}
	f, err := dev.Get(fan3.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Running {
		t.Fatalf("pump was not started after the first device failed")
	}
	if !f.Running {
		t.Fatalf("spare fan was not started after the first device failed")
	}
}
