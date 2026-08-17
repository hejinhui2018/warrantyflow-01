package testfixture

import (
	"testing"
	"time"
)

func TestOverlapSample(t *testing.T) {
	if len(OverlapPauseClaim(time.Now()).Pauses) != 2 {
		t.Fatal("pauses")
	}
}
