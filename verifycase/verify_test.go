package verifycase

import (
	"testing"
	"time"

	"substation/internal/alarm"
	"substation/internal/store"
)

type fakeClock struct {
	t time.Time
}

func (f *fakeClock) Now() time.Time {
	return f.t
}

func TestSbEscalationWindowCurrentTime(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := &fakeClock{t: time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)}
	svc := alarm.New(root, clk)
	a, err := svc.Raise("iv-1", "sen-1", 40, 10*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	clk.t = time.Date(2026, 1, 1, 8, 15, 0, 0, time.UTC)
	escalated, err := svc.Escalate(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !escalated {
		t.Fatalf("alarm must escalate once the window elapses against the current time")
	}
	cur, err := svc.Get(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cur.State != alarm.StateEscalated {
		t.Fatalf("expected escalated state, got %s", cur.State)
	}
}
