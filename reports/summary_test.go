package reports

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"testing"
)

func TestCount(t *testing.T) {
	s := Count([]domain.Claim{{Status: domain.ClaimOpen}, {Status: domain.ClaimResolved}})
	if s.Open != 1 || s.Resolved != 1 {
		t.Fatalf("%+v", s)
	}
}
