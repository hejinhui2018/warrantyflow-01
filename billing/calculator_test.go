package billing

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"testing"
)

func TestTotal(t *testing.T) {
	if Total([]domain.Charge{{Amount: 100}, {Amount: -20}}) != 80 {
		t.Fatal("total")
	}
}
