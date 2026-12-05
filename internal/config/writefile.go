package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// chmodFile is os.Chmod; tests replace it through SetChmodForTest.
var chmodFile = os.Chmod

// renameFile is os.Rename; tests replace it to simulate a failing rename.
var renameFile = os.Rename

// SetChmodForTest replaces the chmod call of the write helper and returns a restore function.
func SetChmodForTest(f func(string, os.FileMode) error) (restore func()) {
	old := chmodFile
	chmodFile = f
	return func() { chmodFile = old }
}

// writeFileReplacing writes data to path via a temp file plus rename. When the temp
// file cannot be created, chmodded or renamed (read-only directory for the container
// user, single-file bind mount), it writes the existing target in place. The mode is
// set before the in-place write; with strictMode a failing chmod aborts the write
// and leaves the file untouched, otherwise it is only logged.
func writeFileReplacing(path string, data []byte, mode os.FileMode, strictMode bool) error {
	tmpErr := writeViaTemp(path, data, mode)
	if tmpErr == nil {
		return nil
	}

	if err := chmodFile(path, mode); err != nil {
		if strictMode {
			return fmt.Errorf("set mode %o on %s: %w", mode, filepath.Base(path), err)
		}
		log.Printf("Warning: could not set mode %o on %s: %v", mode, filepath.Base(path), err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return fmt.Errorf("write %s in place (after temp write failed: %v): %w", filepath.Base(path), tmpErr, err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return fmt.Errorf("write %s in place (after temp write failed: %v): %w", filepath.Base(path), tmpErr, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("write %s in place (after temp write failed: %v): %w", filepath.Base(path), tmpErr, err)
	}
	return nil
}

func writeViaTemp(path string, data []byte, mode os.FileMode) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = chmodFile(tmp.Name(), mode); err != nil {
		return err
	}
	return renameFile(tmp.Name(), path)
}
