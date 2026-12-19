//go:build !windows && !unix

package host

func unixSystemVolume(string) bool { return false }
