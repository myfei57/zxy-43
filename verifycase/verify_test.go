package verifycase

import (
	"testing"

	"substation/internal/device"
	"substation/internal/sensor"
	"substation/internal/store"
)

func TestSbCollectorUsesCurrentSession(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := sensor.SystemClock{}
	sen := sensor.New(root, clk)
	s, err := sen.Register("iv-1", sensor.KindTemperature, "1号温感")
	if err != nil {
		t.Fatal(err)
	}
	sessionA, err := sen.Sessions().CurrentSession(s.ID)
	if err != nil {
		t.Fatal(err)
	}
	coll := device.NewCollector(root, clk, sen.Sessions())
	r1, err := coll.Collect(s.ID, 20)
	if err != nil {
		t.Fatal(err)
	}
	if r1.SessionID != sessionA.ID {
		t.Fatalf("first reading must use session %s, got %s", sessionA.ID, r1.SessionID)
	}
	sessionB, err := sen.Restart(s.ID)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := coll.Collect(s.ID, 21)
	if err != nil {
		t.Fatal(err)
	}
	if r2.SessionID != sessionB.ID {
		t.Fatalf("collector kept the old session handle after restart: got %s want %s", r2.SessionID, sessionB.ID)
	}
}
