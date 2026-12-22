//go:build unix

package privsock

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareCreatesPrivateDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sock")
	if err := Prepare(filepath.Join(dir, "control.sock")); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("perm = %o, want 0700", info.Mode().Perm())
	}
}

func TestPrepareRejectsWorldWritableDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := Prepare(filepath.Join(dir, "control.sock")); err == nil {
		t.Fatal("expected world-writable socket directory to fail")
	}
}

func TestPrepareRejectsSymlinkDirectory(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "real")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := Prepare(filepath.Join(link, "control.sock")); err == nil {
		t.Fatal("expected symlink socket directory to fail")
	}
}
