package tests

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// stubCurl records, per call N in $STUB_DIR: N.args (one argument per line), N.stdin (only when `-H @-` is
// present) and N.body (content of the file named by `--data-binary @<file>`).
const stubCurl = `#!/bin/bash
n=$(( $(ls "$STUB_DIR" | grep -c '\.args$') + 1 ))
printf '%s\n' "$@" >"$STUB_DIR/$n.args"
prev=""
for a in "$@"; do
  if [ "$prev" = "-H" ] && [ "$a" = "@-" ]; then cat >"$STUB_DIR/$n.stdin"; fi
  if [ "$prev" = "--data-binary" ] && [ "${a#@}" != "$a" ]; then cp "${a#@}" "$STUB_DIR/$n.body"; fi
  prev="$a"
done
echo '{}'
`

type scriptRun struct {
	dir, stubDir string
	out          []byte
	err          error
}

// runScript runs scripts/<name> in an empty temp dir with the stub curl first on PATH and only the given env.
func runScript(t *testing.T, name string, env ...string) scriptRun {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not found")
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", name))
	require.NoError(t, err)

	dir, stubDir := t.TempDir(), t.TempDir()
	binDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(binDir, "curl"), []byte(stubCurl), 0o755))

	cmd := exec.Command(bash, script)
	cmd.Dir = dir
	cmd.Env = append([]string{"PATH=" + binDir + ":/usr/bin:/bin", "STUB_DIR=" + stubDir, "TMPDIR=" + dir}, env...)
	out, err := cmd.CombinedOutput()
	return scriptRun{dir: dir, stubDir: stubDir, out: out, err: err}
}

func (r scriptRun) calls(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(r.stubDir, "*.args"))
	require.NoError(t, err)
	return files
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(b)
}

func TestUpdateModelsScript_KeyMissing(t *testing.T) {
	r := runScript(t, "update_models.sh")
	require.Error(t, r.err)
	require.Contains(t, string(r.out), "ADMIN_API_KEY")
	require.Empty(t, r.calls(t))
}

func TestUpdateModelsScript_IgnoresDotenv(t *testing.T) {
	// Run in a dir that holds a .env which sets the key and would create a marker file when sourced.
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not found")
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", "update_models.sh"))
	require.NoError(t, err)
	dir, stubDir, binDir := t.TempDir(), t.TempDir(), t.TempDir()
	marker := filepath.Join(dir, "marker")
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"),
		[]byte("ADMIN_API_KEY=from-dotenv\ntouch "+marker+"\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(binDir, "curl"), []byte(stubCurl), 0o755))

	cmd := exec.Command(bash, script)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + binDir + ":/usr/bin:/bin", "STUB_DIR=" + stubDir}
	require.Error(t, cmd.Run())
	require.NoFileExists(t, marker)
	files, err := filepath.Glob(filepath.Join(stubDir, "*.args"))
	require.NoError(t, err)
	require.Empty(t, files)
}

func TestUpdateModelsScript_NoPlaceholder(t *testing.T) {
	src := readFile(t, filepath.Join("..", "scripts", "update_models.sh"))
	require.NotContains(t, src, "ADMIN_API_KEY:-")
}

func TestUpdateModelsScript_KeySet(t *testing.T) {
	r := runScript(t, "update_models.sh", "ADMIN_API_KEY=test-key")
	require.NoError(t, r.err, string(r.out))
	require.Len(t, r.calls(t), 1)
	require.Equal(t, "X-API-Key: test-key\n", readFile(t, filepath.Join(r.stubDir, "1.stdin")))
	require.NotContains(t, readFile(t, filepath.Join(r.stubDir, "1.args")), "test-key")
}

func TestChatRequestScript(t *testing.T) {
	tests := []struct {
		name, key, header string
	}{
		{"bearer token", "ppm_test", "Authorization: Bearer ppm_test\n"},
		{"admin key", "test-admin-key", "X-API-Key: test-admin-key\n"},
		{"anonymous", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := runScript(t, "test_chat_request.sh", "PIPIMINK_API_KEY="+tc.key)
			require.NoError(t, r.err, string(r.out))
			calls := r.calls(t)
			require.NotEmpty(t, calls)

			seenChat, seenOpenAI := false, false
			for _, argsFile := range calls {
				base := strings.TrimSuffix(argsFile, ".args")
				args := readFile(t, argsFile)
				if tc.key == "" {
					require.NotContains(t, args, "@-")
					require.NoFileExists(t, base+".stdin")
				} else {
					require.Equal(t, tc.header, readFile(t, base+".stdin"))
					require.NotContains(t, args, tc.key)
				}
				var body map[string]any
				require.NoError(t, json.Unmarshal([]byte(readFile(t, base+".body")), &body))
				_, hasMessage := body["message"]
				_, hasMessages := body["messages"]
				require.True(t, hasMessage || hasMessages)
				seenChat = seenChat || strings.Contains(args, "/chat\n")
				seenOpenAI = seenOpenAI || strings.Contains(args, "/v1/chat/completions")
			}
			require.True(t, seenChat)
			require.True(t, seenOpenAI)
		})
	}
}
