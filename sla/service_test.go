package sla

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"testing"
	"time"
)

func TestSLAServiceMarksClaimBreachedAfterOverlappingPauses(t *testing.T) {
	base := time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC)
	c := domain.Claim{ID: "c1", OpenedAt: base, SLA: 14 * time.Hour, Pauses: []domain.Pause{{Start: base.Add(10 * time.Hour), End: base.Add(13 * time.Hour)}, {Start: base.Add(12 * time.Hour), End: base.Add(15 * time.Hour)}}}
	got := NewService(FixedClock{Value: base.Add(20 * time.Hour)}).Evaluate(c)
	if !got.Breached {
		t.Fatalf("active=%v should breach 14h", got.Active)
	}
}
