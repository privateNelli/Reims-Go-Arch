//go:build linux

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/Nwflower/reims-go/internal/privsock"
)

const linuxWebKitOverlayEnv = "REIMS_GO_WEBKIT_OVERLAY"
const linuxHostLibraryPathEnv = "REIMS_GO_HOST_LD_LIBRARY_PATH"

func prepareLinuxClient() {
	if _, set := os.LookupEnv(linuxHostLibraryPathEnv); !set {
		_ = os.Setenv(linuxHostLibraryPathEnv, os.Getenv("LD_LIBRARY_PATH"))
	}
	// Cache WebKit helpers have no RUNPATH, so they need this directory after
	// the client starts. The client itself loads cache WebKit through RUNPATH.
	// The checkout sysroot stays off LD_LIBRARY_PATH so QEMU children keep the
	// host and runtime libraries.
	prependLibraryPath(linuxCacheWebKitLibDir(linuxCheckoutRoot()))
}

func ensureLinuxDesktopHelpers() error {
	if webkitHelpersReady() || os.Getenv(linuxWebKitOverlayEnv) == "1" {
		return nil
	}
	helpers := linuxCacheHelperDir(linuxCheckoutRoot())
	if helpers == "" {
		return nil
	}
	return overlayLinuxWebKitHelpers(helpers)
}

func linuxCheckoutRoot() string {
	exe, err := os.Executable()
	if err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		if root := linuxCheckoutRootFrom(exe); root != "" {
			return root
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	return linuxCheckoutRootFrom(filepath.Join(wd, "reims-go"))
}

func linuxCheckoutRootFrom(exe string) string {
	dir := filepath.Dir(exe)
	for {
		if fileExists(filepath.Join(dir, "go.mod")) && dirExists(filepath.Join(dir, ".debug", "cache")) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func linuxCacheWebKitLibDir(root string) string {
	if root == "" {
		return ""
	}
	return filepath.Join(root, ".debug", "cache", "webkit2gtk-4.1", "root", "usr", "lib")
}

func linuxCacheHelperDir(root string) string {
	if root == "" {
		return ""
	}
	dir := filepath.Join(root, ".debug", "cache", "webkit2gtk-4.1", "root", "usr", "lib", "webkit2gtk-4.1")
	if fileExists(filepath.Join(dir, "WebKitNetworkProcess")) {
		return dir
	}
	return ""
}

func prependLibraryPath(dir string) {
	if !dirExists(dir) {
		return
	}
	current := os.Getenv("LD_LIBRARY_PATH")
	for _, part := range filepath.SplitList(current) {
		if part == dir {
			return
		}
	}
	if current == "" {
		_ = os.Setenv("LD_LIBRARY_PATH", dir)
		return
	}
	_ = os.Setenv("LD_LIBRARY_PATH", dir+string(os.PathListSeparator)+current)
}

func webkitHelpersReady() bool {
	for _, path := range webkitHelperCandidates() {
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			return true
		}
	}
	return false
}

func overlayLinuxWebKitHelpers(helpers string) error {
	bwrap, err := exec.LookPath("bwrap")
	if err != nil {
		return fmt.Errorf("WebKitGTK 4.1 helpers are missing and bubblewrap is unavailable; install webkit2gtk-4.1")
	}
	help, err := exec.Command(bwrap, "--help").CombinedOutput()
	if err != nil || !strings.Contains(string(help), "--overlay-src") {
		return fmt.Errorf("WebKitGTK 4.1 helpers are missing and this bubblewrap cannot overlay them; install webkit2gtk-4.1")
	}
	if !dirExists("/usr/lib") {
		return fmt.Errorf("WebKitGTK 4.1 helpers are missing; install webkit2gtk-4.1")
	}
	work, err := linuxOverlayWorkDir()
	if err != nil {
		return err
	}
	args := linuxWebKitOverlayArgs(bwrap, work, helpers, linuxOverlayProbeCommand(), nil)
	if out, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil {
		detail := strings.TrimSpace(string(out))
		if detail == "" {
			detail = err.Error()
		}
		return fmt.Errorf("WebKitGTK 4.1 helpers are missing and the bubblewrap overlay failed (%s); install webkit2gtk-4.1", detail)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	_ = os.Setenv(linuxWebKitOverlayEnv, "1")
	args = linuxWebKitOverlayArgs(bwrap, work, helpers, exe, os.Args[1:])
	return syscall.Exec(bwrap, args, os.Environ())
}

func linuxOverlayWorkDir() (string, error) {
	base, err := linuxOverlayBaseDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(base, 0o700); err != nil {
		return "", fmt.Errorf("create WebKit overlay directory: %w", err)
	}
	if err := privsock.Prepare(filepath.Join(base, "probe")); err != nil {
		return "", err
	}
	dir := filepath.Join(base, "webkit-overlay-"+strconv.Itoa(os.Getpid()))
	if err := os.MkdirAll(filepath.Join(dir, "upper"), 0o700); err != nil {
		return "", fmt.Errorf("create WebKit overlay directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "work"), 0o700); err != nil {
		return "", fmt.Errorf("create WebKit overlay directory: %w", err)
	}
	if err := privsock.Prepare(filepath.Join(dir, "probe")); err != nil {
		return "", err
	}
	return dir, nil
}

func linuxOverlayBaseDir() (string, error) {
	if runtimeDir := os.Getenv("XDG_RUNTIME_DIR"); runtimeDir != "" {
		return filepath.Join(runtimeDir, "reims-go"), nil
	}
	cache, err := os.UserCacheDir()
	if err != nil || cache == "" {
		return "", fmt.Errorf("WebKitGTK 4.1 helpers are missing and no private overlay directory is available; install webkit2gtk-4.1")
	}
	return filepath.Join(cache, "reims-go"), nil
}

func linuxOverlayProbeCommand() string {
	if path, err := exec.LookPath("true"); err == nil {
		return path
	}
	exe, err := os.Executable()
	if err != nil {
		return "true"
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved
	}
	return exe
}

func linuxWebKitOverlayArgs(bwrap, work, helpers, command string, args []string) []string {
	out := []string{
		bwrap,
		"--bind", "/", "/",
		"--dev-bind", "/dev", "/dev",
		"--proc", "/proc",
		"--overlay-src", "/usr/lib",
		"--overlay", filepath.Join(work, "upper"), filepath.Join(work, "work"), "/usr/lib",
		"--dir", "/usr/lib/webkit2gtk-4.1",
		"--bind", helpers, "/usr/lib/webkit2gtk-4.1",
		"--", command,
	}
	return append(out, args...)
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func dirExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}
