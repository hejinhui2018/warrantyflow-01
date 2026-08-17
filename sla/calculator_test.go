package sla

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"testing"
	"time"
)

func TestCalculateActiveDurationMergesOverlappingPauses(t *testing.T) {
	base := time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC)
	c := domain.Claim{OpenedAt: base, Pauses: []domain.Pause{{Reason: "customer", Start: base.Add(10 * time.Hour), End: base.Add(13 * time.Hour)}, {Reason: "part", Start: base.Add(12 * time.Hour), End: base.Add(15 * time.Hour)}}}
	if got := ActiveDuration(c, base.Add(20*time.Hour)); got != 15*time.Hour {
		t.Fatalf("active=%v, want 15h", got)
	}
}

func TestCalculateActiveDurationClipsPausesToLifecycle(t *testing.T) {
	base := time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC)
	c := domain.Claim{OpenedAt: base, ClosedAt: base.Add(10 * time.Hour), Pauses: []domain.Pause{{Start: base.Add(-time.Hour), End: base.Add(2 * time.Hour)}, {Start: base.Add(9 * time.Hour), End: base.Add(12 * time.Hour)}}}
	if got := ActiveDuration(c, base.Add(20*time.Hour)); got != 7*time.Hour {
		t.Fatalf("active=%v", got)
	}
}
