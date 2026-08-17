package claims

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"testing"
	"time"
)

func TestAddPauseRejectsEmptyWindow(t *testing.T) {
	c := domain.Claim{}
	now := time.Now()
	AddPause(&c, "x", now, now)
	if len(c.Pauses) != 0 {
		t.Fatal("invalid pause added")
	}
}
