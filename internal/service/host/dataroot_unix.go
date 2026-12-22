//go:build unix

package host

import (
	"path/filepath"
	"syscall"
)

func unixSystemVolume(dir string) bool {
	ancestor := existingAncestor(dir)
	var vol, root syscall.Stat_t
	if syscall.Stat(ancestor, &vol) != nil || syscall.Stat(string(filepath.Separator), &root) != nil {
		return false
	}
	return vol.Dev == root.Dev
}

func dataRootReadOnlyWritable(dir string) bool {
	return syscall.Access(dir, 0x2) == nil
}
