//go:build linux

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxCheckoutRootFromWalksUpToCache(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".debug", "cache"), 0o755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(root, ".debug", "runs", "linux-client", "reims-go")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := linuxCheckoutRootFrom(exe); got != root {
		t.Fatalf("linuxCheckoutRootFrom = %q, want %q", got, root)
	}
}

func TestLinuxCheckoutRootFromIgnoresUnrelatedBinary(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "reims-go")
	if got := linuxCheckoutRootFrom(exe); got != "" {
		t.Fatalf("linuxCheckoutRootFrom = %q, want empty", got)
	}
}

func TestLinuxCacheHelperDirRequiresNetworkProcess(t *testing.T) {
	root := t.TempDir()
	if got := linuxCacheHelperDir(root); got != "" {
		t.Fatalf("linuxCacheHelperDir = %q, want empty", got)
	}
	dir := filepath.Join(root, ".debug", "cache", "webkit2gtk-4.1", "root", "usr", "lib", "webkit2gtk-4.1")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	helper := filepath.Join(dir, "WebKitNetworkProcess")
	if err := os.WriteFile(helper, []byte("helper"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := linuxCacheHelperDir(root); got != dir {
		t.Fatalf("linuxCacheHelperDir = %q, want %q", got, dir)
	}
}

func TestPrependLibraryPathPutsCacheFirst(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LD_LIBRARY_PATH", "/usr/lib")
	prependLibraryPath(dir)
	got := os.Getenv("LD_LIBRARY_PATH")
	want := dir + string(os.PathListSeparator) + "/usr/lib"
	if got != want {
		t.Fatalf("LD_LIBRARY_PATH = %q, want %q", got, want)
	}
	prependLibraryPath(dir)
	if os.Getenv("LD_LIBRARY_PATH") != want {
		t.Fatalf("LD_LIBRARY_PATH duplicated cache dir: %q", os.Getenv("LD_LIBRARY_PATH"))
	}
}

func TestWebKitHelpersReadyIgnoresCacheOnlyHelpers(t *testing.T) {
	if linuxCacheHelperDir("") != "" {
		t.Fatal("empty checkout root should not expose cache helpers")
	}
	if webkitHelpersReady() {
		for _, path := range webkitHelperCandidates() {
			if st, err := os.Stat(path); err == nil && !st.IsDir() && !linuxCacheHelperPath(path) {
				return
			}
		}
		t.Fatal("webkitHelpersReady succeeded without a distro helper")
	}
}

func TestLinuxOverlayProbeCommandResolvesTrue(t *testing.T) {
	got := linuxOverlayProbeCommand()
	if got == "" {
		t.Fatal("linuxOverlayProbeCommand returned empty")
	}
	if path, err := exec.LookPath("true"); err == nil && got != path {
		t.Fatalf("linuxOverlayProbeCommand = %q, want %q", got, path)
	}
	if got == "/bin/true" && !fileExists("/bin/true") {
		t.Fatal("probe command is hardcoded /bin/true on a host without that path")
	}
}

func TestLinuxWebKitOverlayArgsBindHelpers(t *testing.T) {
	work := filepath.Join(t.TempDir(), "overlay")
	helpers := filepath.Join(t.TempDir(), "helpers")
	got := strings.Join(linuxWebKitOverlayArgs("/usr/bin/bwrap", work, helpers, "/bin/reims-go", []string{"doctor"}), " ")
	for _, want := range []string{
		"--overlay-src /usr/lib",
		"--overlay " + filepath.Join(work, "upper") + " " + filepath.Join(work, "work") + " /usr/lib",
		"--bind " + helpers + " /usr/lib/webkit2gtk-4.1",
		"-- /bin/reims-go doctor",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("overlay args missing %q in %q", want, got)
		}
	}
}
