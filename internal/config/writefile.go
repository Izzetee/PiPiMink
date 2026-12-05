package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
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

// cannotCreateHere reports errors that mean "no file can be created or replaced in this
// directory" (permission denied, read-only filesystem, EBUSY of a bind-mounted file).
// Only these allow the in-place fallback; disk full, I/O errors and the like are returned.
func cannotCreateHere(err error) bool {
	return errors.Is(err, fs.ErrPermission) || errors.Is(err, syscall.EROFS) || errors.Is(err, syscall.EBUSY)
}

// writeFileReplacing writes data to path via a temp file plus rename. When that fails
// with an error of cannotCreateHere (read-only directory for the container user,
// single-file bind mount), it writes the existing target in place. With strictMode the
// target is chmodded to mode before the in-place write and a failing chmod aborts the
// write, leaving the file untouched; without it the existing mode is kept.
func writeFileReplacing(path string, data []byte, mode os.FileMode, strictMode bool) error {
	if ReadOnly() {
		return ErrConfigReadOnly
	}
	tmpErr := writeViaTemp(path, data, mode)
	if tmpErr == nil {
		return nil
	}
	if !cannotCreateHere(tmpErr) {
		return tmpErr
	}

	if strictMode {
		if err := chmodFile(path, mode); err != nil {
			return fmt.Errorf("set mode %o on %s: %w", mode, filepath.Base(path), err)
		}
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
