//go:build windows

package privsock

import (
	"fmt"
	"os"
)

func prepareDir(dir string) error {
	if dir == "" || dir == "." {
		return fmt.Errorf("unix socket directory is missing")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create unix socket directory %s: %w", dir, err)
	}
	return nil
}

func suitableDir(string) bool { return true }
