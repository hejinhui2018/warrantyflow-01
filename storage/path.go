package storage

import (
	"path/filepath"
	"strings"
)

func SafeName(s string) string { s = strings.ReplaceAll(s, "..", ""); return filepath.Base(s) }
