//go:build linux

package host

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	hostpkg "github.com/Nwflower/reims-go/internal/host"
)

func TestLinuxSuggestDataRootsAvoidWindowsLayouts(t *testing.T) {
	choices := SuggestDataRoots()
	if len(choices) == 0 {
		t.Fatal("expected at least one Linux data-root suggestion")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "reims-go-data")
	foundHome := false
	for _, choice := range choices {
		if strings.Contains(choice.Path, string(filepath.Separator)+"Data"+string(filepath.Separator)+"reims-go") {
			t.Fatalf("Linux suggestion used a Windows layout: %q", choice.Path)
		}
		if choice.Path == want {
			foundHome = true
		}
	}
	if !foundHome {
		t.Fatalf("missing default %q in %#v", want, choices)
	}
	for _, choice := range choices {
		if err := CheckWritable(existingAncestor(choice.Path)); err != nil {
			t.Fatalf("suggested unwritable data root %q: %v", choice.Path, err)
		}
		if choice.Path == "/root/reims-go-data" {
			t.Fatalf("suggested root-only data folder: %#v", choices)
		}
	}
}

func TestLinuxListDrivesIncludesRoot(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux mounts")
	}
	found := false
	for _, drive := range hostpkg.ListDrives() {
		if drive.Root == "/" && drive.System {
			found = true
		}
	}
	if !found {
		t.Fatalf("ListDrives = %#v, want the root filesystem", hostpkg.ListDrives())
	}
}
