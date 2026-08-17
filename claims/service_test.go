package claims

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"testing"
	"time"
)

func TestServiceTransition(t *testing.T) {
	r := NewRepository()
	s := NewService(r)
	now := time.Now()
	s.Open(domain.Claim{ID: "c1", OpenedAt: now})
	if err := s.Transition("c1", domain.ClaimInService, now); err != nil {
		t.Fatal(err)
	}
}
