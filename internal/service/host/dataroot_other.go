//go:build !windows && !unix

package host

import "os"

func unixSystemVolume(string) bool { return false }

func dataRootReadOnlyWritable(dir string) bool {
	f, err := os.Open(dir)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}
