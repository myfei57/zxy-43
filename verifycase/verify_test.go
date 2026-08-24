package verifycase

import (
	"testing"
	"time"

	"substation/internal/alarm"
	"substation/internal/env"
	"substation/internal/sensor"
	"substation/internal/store"
)

func TestSbEnvRolloverNoGap(t *testing.T) {
	root := store.NewRoot(t.TempDir())
	clk := sensor.SystemClock{}
	al := alarm.New(root, clk)
	svc := env.New(root, clk, al, 5*time.Minute)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 4; i++ {
		r := sensor.Reading{
			ID:         "r",
			SensorID:   "sen-1",
			SessionID:  "s",
			IntervalID: "iv-1",
			Kind:       sensor.KindTemperature,
			At:         base.Add(time.Duration(i) * 5 * time.Minute),
			Value:      30 + float64(i),
		}
		if _, err := svc.Ingest(r); err != nil {
			t.Fatal(err)
		}
	}
	wins, err := svc.Windows("iv-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(wins) != 4 {
		t.Fatalf("expected 4 windows, got %d", len(wins))
	}
	for i := 1; i < len(wins); i++ {
		if !wins[i].Start.Equal(wins[i-1].End) {
			t.Fatalf("window gap: window %d starts %s but previous ends %s", i, wins[i].Start, wins[i-1].End)
		}
	}
}
