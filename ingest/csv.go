package ingest

import (
	"encoding/csv"
	"io"
)

func ReadRows(r io.Reader) ([][]string, error) { return csv.NewReader(r).ReadAll() }
