package verifycase

import (
	"testing"

	"substation/internal/audit"
	"substation/internal/device"
	"substation/internal/door"
	"substation/internal/sensor"
	"substation/internal/sfd"
	"substation/internal/store"
)

func TestSbSfdRecoveryHysteresisStable(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := sensor.SystemClock{}
	aud := audit.New(root, clk)
	doors := door.New(root, clk, aud)
	d, err := doors.Register("继保室门禁", "iv-2")
	if err != nil {
		t.Fatal(err)
	}
	dev := device.New(root, clk)
	fan, err := dev.Register("st-1", "iv-2", device.KindVent, "排烟风机", "")
	if err != nil {
		t.Fatal(err)
	}
	sf := sfd.New(root, clk, dev, doors)
	if err := sf.Configure("iv-2", 30, 1, fan.ID, d.ID); err != nil {
		t.Fatal(err)
	}
	st1, err := sf.Evaluate("iv-2", 30.0)
	if err != nil {
		t.Fatal(err)
	}
	if !st1.Interlock {
		t.Fatal("interlock must engage at the limit")
	}
	st2, err := sf.Evaluate("iv-2", 29.5)
	if err != nil {
		t.Fatal(err)
	}
	if !st2.Interlock {
		t.Fatalf("interlock must stay engaged inside the recovery band")
	}
	st3, err := sf.Evaluate("iv-2", 28.9)
	if err != nil {
		t.Fatal(err)
	}
	if st3.Interlock {
		t.Fatalf("interlock must clear below the recovery band")
	}
}
