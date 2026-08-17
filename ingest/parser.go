package ingest

import (
	"fmt"
	"github.com/hejinhui2018/warrantyflow-01/domain"
)

func ClaimFromRow(row []string) (domain.Claim, error) {
	if len(row) < 3 {
		return domain.Claim{}, fmt.Errorf("expected id, customer, product")
	}
	return domain.Claim{ID: domain.ClaimID(row[0]), CustomerID: domain.CustomerID(row[1]), ProductID: domain.ProductID(row[2])}, nil
}
