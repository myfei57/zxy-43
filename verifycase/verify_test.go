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

func TestSbFanBeforeDoorAlarm(t *testing.T) {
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
	if err := sf.Configure("iv-2", 1000, 50, fan.ID, d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := sf.Evaluate("iv-2", 1200); err != nil {
		t.Fatal(err)
	}
	fanCmds, err := dev.Commands(fan.ID)
	if err != nil {
		t.Fatal(err)
	}
	alarms, err := doors.AlarmRecords(d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(fanCmds) == 0 || len(alarms) == 0 {
		t.Fatalf("expected a fan command and a door alarm, got %d commands and %d alarms", len(fanCmds), len(alarms))
	}
	fanSeq := fanCmds[len(fanCmds)-1].Seq
	alarmSeq := alarms[len(alarms)-1].Seq
	if fanSeq >= alarmSeq {
		t.Fatalf("exhaust fan must start before the door alarm: fan=%d alarm=%d", fanSeq, alarmSeq)
	}
}
