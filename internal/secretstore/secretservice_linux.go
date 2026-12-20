//go:build linux

package secretstore

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Provider is the stable host credential identifier on Linux.
const Provider = "secret_service"

const masterAccount = "master-v1"

func Native() Store { return newVault(secretServicePrefix, loadMasterKey) }

// loadMasterKey prefers an existing session-bus fallback key so a later
// Secret Service login cannot silently replace credentials created offline.
// Reads never create a key. The fallback file lives in the user config
// directory, not the data root, so copying a data folder cannot migrate it.
func loadMasterKey(create bool) ([]byte, error) {
	path, err := fallbackKeyPath()
	if err != nil {
		return nil, err
	}
	if raw, err := readMasterFile(path); err == nil {
		return raw, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	raw, err := secretServiceMasterKey(masterAccount, create)
	if err == nil {
		return raw, nil
	}
	if !secretServiceUnavailable(err) {
		return nil, err
	}
	return fallbackMasterKey(path, create)
}

func fallbackKeyPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return filepath.Join(dir, "reims-go", "plugin-secrets.master"), nil
}

func readMasterFile(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) != 32 {
		return nil, ErrCorrupt
	}
	return raw, nil
}

func fallbackMasterKey(path string, create bool) ([]byte, error) {
	raw, err := readMasterFile(path)
	if err == nil {
		return raw, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if !create {
		return nil, ErrUnavailable
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	raw = make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if os.IsExist(err) {
			return readMasterFile(path)
		}
		clear(raw)
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	_, writeErr := f.Write(raw)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(path)
		clear(raw)
		if writeErr != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnavailable, writeErr)
		}
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, closeErr)
	}
	return raw, nil
}
