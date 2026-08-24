package verifycase

import (
	"testing"
	"time"

	"substation/internal/audit"
	"substation/internal/door"
	"substation/internal/sensor"
	"substation/internal/store"
)

func TestSbAuthPriorityFallsBack(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := sensor.SystemClock{}
	aud := audit.New(root, clk)
	svc := door.New(root, clk, aud)
	d, err := svc.Register("主控室门禁", "iv-1")
	if err != nil {
		t.Fatal(err)
	}
	now := clk.Now()
	perm := store.DoorGrant{
		ID:        "perm-1",
		DoorID:    d.ID,
		SubjectID: "值班甲",
		Kind:      store.GrantPermanent,
		Priority:  10,
		ValidFrom: now.Add(-time.Hour),
		Active:    true,
	}
	if err := store.SaveGrant(root, perm); err != nil {
		t.Fatal(err)
	}
	temp := store.DoorGrant{
		ID:        "temp-1",
		DoorID:    d.ID,
		SubjectID: "外包乙",
		Kind:      store.GrantTemporary,
		Priority:  20,
		ValidFrom: now.Add(-time.Hour),
		ValidUntil: now.Add(-time.Minute),
		Active:    true,
	}
	if err := store.SaveGrant(root, temp); err != nil {
		t.Fatal(err)
	}
	decision, err := svc.Request(d.ID, "值班甲")
	if err != nil {
		t.Fatalf("permanent holder must regain access after the temp grant expires: %v", err)
	}
	if !decision.Allowed {
		t.Fatalf("expected an allowed decision, got %+v", decision)
	}
}
