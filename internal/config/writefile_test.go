package config

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func skipIfRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("directory permissions do not apply to root")
	}
}

func noTmpFiles(t *testing.T, dir string) {
	t.Helper()
	m, err := filepath.Glob(filepath.Join(dir, "*.tmp*"))
	require.NoError(t, err)
	assert.Empty(t, m)
}

func TestWriteFileReplacing_ReadOnlyDirectory(t *testing.T) {
	skipIfRoot(t)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "providers.json"), []byte("[]"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte("A=1\n"), 0644))
	require.NoError(t, os.Chmod(dir, 0555))
	t.Cleanup(func() { _ = os.Chmod(dir, 0755) })
	t.Chdir(dir)

	require.NoError(t, SaveProviders(filepath.Join(dir, "providers.json"), []ProviderConfig{{Name: "x"}}))
	require.NoError(t, PatchDotEnv(map[string]string{"B": "2"}))

	got, err := os.ReadFile(filepath.Join(dir, "providers.json"))
	require.NoError(t, err)
	assert.Contains(t, string(got), `"x"`)
	env, err := ReadDotEnv()
	require.NoError(t, err)
	assert.Equal(t, "2", env["B"])
	noTmpFiles(t, dir)
	st, err := os.Stat(filepath.Join(dir, ".env"))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), st.Mode().Perm())
}

func TestWriteFileReplacing_RenameFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f")
	require.NoError(t, os.WriteFile(path, []byte("old"), 0640))
	require.NoError(t, os.Chmod(path, 0640))
	old := renameFile
	renameFile = func(string, string) error { return syscall.EBUSY }
	defer func() { renameFile = old }()

	require.NoError(t, writeFileReplacing(path, []byte("new"), 0644, false))
	got, _ := os.ReadFile(path)
	assert.Equal(t, "new", string(got))
	noTmpFiles(t, dir)
	st, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0640), st.Mode().Perm(), "non-strict write keeps the existing mode")
}

func TestWriteFileReplacing_OtherErrorsNotInPlace(t *testing.T) {
	for _, e := range []error{syscall.ENOSPC, syscall.EIO} {
		dir := t.TempDir()
		path := filepath.Join(dir, "f")
		require.NoError(t, os.WriteFile(path, []byte("old"), 0644))
		old := renameFile
		renameFile = func(string, string) error { return e }

		err := writeFileReplacing(path, []byte("new"), 0644, false)
		renameFile = old

		require.ErrorIs(t, err, e)
		got, _ := os.ReadFile(path)
		assert.Equal(t, "old", string(got), e.Error())
		noTmpFiles(t, dir)
	}
}

func TestWriteDotEnv_NewFileMode0600(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	require.NoError(t, PatchDotEnv(map[string]string{"A": "1"}))
	st, err := os.Stat(filepath.Join(dir, ".env"))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), st.Mode().Perm())
}

func TestWriteDotEnv_ExistingFileWidenedModeFixed(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	p := filepath.Join(dir, ".env")
	require.NoError(t, os.WriteFile(p, []byte("A=1\n"), 0644))
	require.NoError(t, os.Chmod(p, 0644))
	require.NoError(t, PatchDotEnv(map[string]string{"B": "2"}))
	st, _ := os.Stat(p)
	assert.Equal(t, os.FileMode(0600), st.Mode().Perm())
}

func TestWriteDotEnv_ModeCannotBeSetRefuses(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	p := filepath.Join(dir, ".env")
	require.NoError(t, os.WriteFile(p, []byte("A=1\n"), 0644))
	restore := SetChmodForTest(func(string, os.FileMode) error { return fmt.Errorf("denied: %w", fs.ErrPermission) })
	defer restore()

	require.Error(t, PatchDotEnv(map[string]string{"B": "2"}))
	got, _ := os.ReadFile(p)
	assert.Equal(t, "A=1\n", string(got))
	noTmpFiles(t, dir)
}
