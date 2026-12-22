// Package privsock prepares owner-only directories for local Unix sockets.
package privsock

import "path/filepath"

// Prepare ensures the parent directory of socketPath is a private directory
// owned by the current user. Missing directories are created with mode 0700.
func Prepare(socketPath string) error {
	return prepareDir(filepath.Dir(socketPath))
}

// Suitable reports whether dir can host a private Unix socket. Missing
// directories are suitable because Prepare creates them as 0700.
func Suitable(dir string) bool {
	return suitableDir(dir)
}

// ChooseSocketPath returns the first candidate whose parent directory is
// suitable. If none are suitable, it returns the last candidate.
func ChooseSocketPath(candidates []string) string {
	var last string
	for _, cand := range candidates {
		if cand == "" {
			continue
		}
		last = cand
		if Suitable(filepath.Dir(cand)) {
			return cand
		}
	}
	return last
}
