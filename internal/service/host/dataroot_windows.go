//go:build windows

package host

func unixSystemVolume(string) bool { return false }

func dataRootReadOnlyWritable(dir string) bool {
	return CheckWritable(dir) == nil
}
