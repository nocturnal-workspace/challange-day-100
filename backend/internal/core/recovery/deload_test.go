package recovery

import (
	"testing"
	"time"
)

func TestDueAtConfiguredCadence(t *testing.T) {
	lastDeload := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if Due(lastDeload, lastDeload.Add(39*24*time.Hour), 40) {
		t.Fatal("Due() returned true before the 40-day cadence")
	}
	if !Due(lastDeload, lastDeload.Add(40*24*time.Hour), 40) {
		t.Fatal("Due() returned false at the 40-day cadence")
	}
}

func TestDueUsesDefaultForOutOfRangeCadence(t *testing.T) {
	lastDeload := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if !Due(lastDeload, lastDeload.Add(DefaultDeloadDays*24*time.Hour), 10) {
		t.Fatal("Due() did not apply the default cadence")
	}
}
