package storage

import (
	"os"
	"path/filepath"
)

func WriteAtomic(name string, data []byte) error {
	tmp := name + ".tmp"
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, name)
}
