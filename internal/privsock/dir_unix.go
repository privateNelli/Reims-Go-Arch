//go:build unix

package privsock

import (
	"fmt"
	"os"
	"syscall"
)

func prepareDir(dir string) error {
	if dir == "" || dir == "." {
		return fmt.Errorf("unix socket directory is missing")
	}
	info, err := os.Lstat(dir)
	created := false
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("inspect unix socket directory %s: %w", dir, err)
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("create unix socket directory %s: %w", dir, err)
		}
		created = true
		info, err = os.Lstat(dir)
		if err != nil {
			return fmt.Errorf("inspect unix socket directory %s: %w", dir, err)
		}
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("unix socket directory %s is not a private directory", dir)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(st.Uid) != os.Getuid() {
		return fmt.Errorf("unix socket directory %s is not owned by the current user", dir)
	}
	perm := info.Mode().Perm()
	if perm&0o022 != 0 {
		return fmt.Errorf("unix socket directory %s is writable by other users", dir)
	}
	if created && perm != 0o700 {
		if err := os.Chmod(dir, 0o700); err != nil {
			return fmt.Errorf("restrict unix socket directory %s: %w", dir, err)
		}
		info, err = os.Lstat(dir)
		if err != nil {
			return fmt.Errorf("inspect unix socket directory %s: %w", dir, err)
		}
		if info.Mode().Perm() != 0o700 {
			return fmt.Errorf("unix socket directory %s is not private", dir)
		}
	}
	return nil
}

func suitableDir(dir string) bool {
	if dir == "" || dir == "." {
		return false
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return os.IsNotExist(err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(st.Uid) != os.Getuid() {
		return false
	}
	return info.Mode().Perm()&0o022 == 0
}
