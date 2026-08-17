package reports

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"github.com/hejinhui2018/warrantyflow-01/sla"
	"testing"
	"time"
)

func TestBreachReportIncludesOverdueReopenedClaim(t *testing.T) {
	base := time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC)
	c := domain.Claim{ID: "claim-overdue", Status: domain.ClaimOpen, OpenedAt: base, SLA: 14 * time.Hour, Pauses: []domain.Pause{{Reason: "customer", Start: base.Add(10 * time.Hour), End: base.Add(13 * time.Hour)}, {Reason: "part", Start: base.Add(12 * time.Hour), End: base.Add(15 * time.Hour)}}}
	rows := Breaches([]domain.Claim{c}, sla.NewService(sla.FixedClock{Value: base.Add(20 * time.Hour)}))
	if len(rows) != 1 {
		t.Fatalf("rows=%d, want 1", len(rows))
	}
}
