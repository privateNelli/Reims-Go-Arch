//go:build linux

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRequireWebKitHelpersAcceptsInstalledHelper(t *testing.T) {
	dir := t.TempDir()
	helper := filepath.Join(dir, "WebKitNetworkProcess")
	if err := os.WriteFile(helper, []byte("helper"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := requireWebKitHelperPaths([]string{filepath.Join(dir, "missing"), helper}); err != nil {
		t.Fatal(err)
	}
}

func TestRequireWebKitHelpersReportsMissingPackage(t *testing.T) {
	err := requireWebKitHelperPaths([]string{filepath.Join(t.TempDir(), "WebKitNetworkProcess")})
	if err == nil || !strings.Contains(err.Error(), "webkit2gtk-4.1") {
		t.Fatalf("requireWebKitHelperPaths = %v, want missing webkit2gtk-4.1", err)
	}
}
