//go:build !linux

package main

func prepareLinuxClient() {}

func ensureLinuxDesktopHelpers() error { return nil }
