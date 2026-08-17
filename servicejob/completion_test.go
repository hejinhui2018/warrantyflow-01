package servicejob

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"testing"
	"time"
)

func TestComplete(t *testing.T) {
	j := Complete(domain.ServiceJob{}, time.Now())
	if j.CompletedAt.IsZero() {
		t.Fatal("complete")
	}
}
