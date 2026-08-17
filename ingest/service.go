package ingest

import (
	"github.com/hejinhui2018/warrantyflow-01/claims"
	"github.com/hejinhui2018/warrantyflow-01/domain"
)

func SaveAll(repo *claims.Repository, items []domain.Claim) {
	for _, c := range items {
		repo.Save(c)
	}
}
