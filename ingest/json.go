package ingest

import (
	"encoding/json"
	"github.com/hejinhui2018/warrantyflow-01/domain"
)

func ParseJSON(data []byte) ([]domain.Claim, error) {
	var out []domain.Claim
	err := json.Unmarshal(data, &out)
	return out, err
}
