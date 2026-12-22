// Package privsock prepares owner-only directories for local Unix sockets.
package privsock

import "path/filepath"

// Prepare ensures the parent directory of socketPath is a private directory
// owned by the current user. Missing directories are created with mode 0700.
func Prepare(socketPath string) error {
	return prepareDir(filepath.Dir(socketPath))
}
