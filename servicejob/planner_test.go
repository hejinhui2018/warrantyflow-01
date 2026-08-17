package servicejob

import "testing"

func TestPlan(t *testing.T) {
	j := Plan("j1", "c1", "tech")
	if j.ClaimID != "c1" {
		t.Fatal("claim")
	}
}
