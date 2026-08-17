package ingest

import "testing"

func TestClaimFromRow(t *testing.T) {
	c, err := ClaimFromRow([]string{"c", "u", "p"})
	if err != nil || c.ID != "c" {
		t.Fatal("parse")
	}
}
