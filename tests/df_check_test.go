package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// dfCheckStub records its call in $STUB_LOG ("<name> <args>"), prints "1" as psql, fails when it is the tool named by
// $STUB_FAIL, and for go also records only whether DATABASE_URL is set (never its value).
const dfCheckStub = `#!/bin/sh
n=${0##*/}
if [ -n "${DATABASE_URL+x}" ]; then s=set; else s=unset; fi
if [ "$n" = go ]; then echo "$n $* db=$s" >>"$STUB_LOG"; elif [ "$n" = git ]; then echo "$n $* gitcfg=$GIT_CONFIG_KEY_0=$GIT_CONFIG_VALUE_0 count=$GIT_CONFIG_COUNT" >>"$STUB_LOG"; else echo "$n $*" >>"$STUB_LOG"; fi
[ "$n" != psql ] || echo 1
case " $* " in *" ${STUB_FAIL_ARG:-@none@} "*) [ "$STUB_FAIL" != "$n" ] || exit 1 ;; esac
[ "$STUB_FAIL" != "$n" ] || [ -n "${STUB_FAIL_ARG+x}" ]
`

const dfSafetyStub = `#!/bin/sh
echo "safety-check.sh $*" >>"$STUB_LOG"
`

// posixTools are linked into the stub PATH so that the script finds no real go, npm, openspec or database tool.
var posixTools = []string{"bash", "sh", "env", "cat", "grep", "sed", "awk", "tr", "cut", "mktemp", "rm", "mkdir", "id",
	"dirname", "basename", "head", "tail", "sleep", "uname", "printf", "cp", "ls", "chmod"}

type dfRun struct {
	log string
	out string
	err error
}

// runDfCheck copies scripts/df-check.sh next to a stub safety-check.sh in a temporary tree, puts the given stub tools
// first on a PATH that holds nothing else but POSIX utilities and runs it with args.
func runDfCheck(t *testing.T, tools []string, env []string, args ...string) dfRun {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "scripts", "df-check.sh"))
	require.NoError(t, err)
	root, bin := t.TempDir(), t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "scripts"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "web", "console"), 0o755))
	script := filepath.Join(root, "scripts", "df-check.sh")
	require.NoError(t, os.WriteFile(script, src, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "scripts", "safety-check.sh"), []byte(dfSafetyStub), 0o755))
	for _, name := range tools {
		require.NoError(t, os.WriteFile(filepath.Join(bin, name), []byte(dfCheckStub), 0o755))
	}
	for _, name := range posixTools {
		if p, err := exec.LookPath(name); err == nil {
			require.NoError(t, os.Symlink(p, filepath.Join(bin, name)))
		}
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not found")
	}
	log := filepath.Join(t.TempDir(), "calls.log")
	require.NoError(t, os.WriteFile(log, nil, 0o644))

	cmd := exec.Command(bash, append([]string{script}, args...)...)
	cmd.Dir = root
	cmd.Env = append([]string{"PATH=" + bin, "STUB_LOG=" + log, "TMPDIR=" + t.TempDir(), "HOME=" + root}, env...)
	out, runErr := cmd.CombinedOutput()
	calls, err := os.ReadFile(log)
	require.NoError(t, err)
	return dfRun{log: string(calls), out: string(out), err: runErr}
}

var dfBase = []string{"git", "go", "gofmt", "node", "npm", "npx", "openspec", "markdownlint-cli2", "gitleaks"}
var dfPg = []string{"initdb", "pg_ctl", "createdb", "psql"}

func without(list []string, drop string) []string {
	var out []string
	for _, s := range list {
		if s != drop {
			out = append(out, s)
		}
	}
	return out
}

func TestDfCheck_MissingMandatoryToolFailsBeforeAnyCheck(t *testing.T) {
	// no npx stub either: the preflight falls back to it for the npm tools and would call it
	r := runDfCheck(t, without(without(dfBase, "openspec"), "npx"), nil)
	require.Error(t, r.err)
	require.Contains(t, r.out, "fail preflight (missing: openspec)")
	require.Empty(t, r.log, "no stub is called")
}

func TestDfCheck_AllPassing(t *testing.T) {
	r := runDfCheck(t, append(append([]string{}, dfBase...), "golangci-lint"), nil)
	require.NoError(t, r.err, r.out)
	require.Contains(t, r.out, "ok golangci-lint")
	require.Contains(t, r.out, "ok safety")
	require.Contains(t, r.out, " 0 fail, 0 skip")
	require.Contains(t, r.log, "go test -short ./... db=unset")
	require.Contains(t, r.log, "go mod tidy -diff")
	require.Contains(t, r.log, "openspec validate --all --strict")
}

func TestDfCheck_TrustsTheCheckoutThroughTheEnvironment(t *testing.T) {
	r := runDfCheck(t, dfBase, nil)
	require.NoError(t, r.err, r.out)
	require.Regexp(t, `git rev-parse .* gitcfg=safe\.directory=\S+ count=1`, r.log)
	// an existing configuration count is extended, not replaced
	r = runDfCheck(t, dfBase, []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=core.abbrev", "GIT_CONFIG_VALUE_0=12"})
	require.NoError(t, r.err, r.out)
	require.Regexp(t, `git rev-parse .* gitcfg=core\.abbrev=12 count=2`, r.log)
}

func TestDfCheck_MissingOptionalToolIsSkipped(t *testing.T) {
	r := runDfCheck(t, dfBase, nil)
	require.NoError(t, r.err, r.out)
	require.Contains(t, r.out, "skip golangci-lint (not installed)")
	require.Contains(t, r.out, " 0 fail, 1 skip")
}

func TestDfCheck_FailingCheckShowsOutputAndExits1(t *testing.T) {
	r := runDfCheck(t, dfBase, []string{"STUB_FAIL=go"})
	require.Error(t, r.err)
	require.Contains(t, r.out, "fail vet")
	require.Contains(t, r.out, "fail go-test")
}

func TestDfCheck_DbSetupFailureNeverUsesInheritedDatabase(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("the root refusal comes first")
	}
	// a dummy value, not a real address
	r := runDfCheck(t, append(append([]string{}, dfBase...), dfPg...),
		[]string{"STUB_FAIL=initdb", "DATABASE_URL=placeholder-not-a-database"}, "--db")
	require.Error(t, r.err)
	require.Contains(t, r.out, "fail db")
	require.Contains(t, r.log, "go test -short ./... db=unset")
	require.NotContains(t, r.log, "placeholder-not-a-database")
}

func TestDfCheck_DbExportsThrowawayDatabaseAndRunsLiveTests(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("the root refusal comes first")
	}
	r := runDfCheck(t, append(append([]string{}, dfBase...), dfPg...), nil, "--db")
	require.NoError(t, r.err, r.out)
	require.Contains(t, r.out, "ok db")
	require.Contains(t, r.log, "go test ./... db=set")
	require.Contains(t, r.log, "pg_ctl -D")
	require.Contains(t, r.log, " stop")
}

func TestDfCheck_DbSelftestRunsNoOtherCheck(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("the root refusal comes first")
	}
	r := runDfCheck(t, append(append([]string{}, dfBase...), dfPg...), nil, "--db-selftest")
	require.NoError(t, r.err, r.out)
	require.Contains(t, r.out, "ok db")
	require.NotContains(t, r.log, "go ")
	require.NotContains(t, r.log, "npm ")
}

func TestDfCheck_DbStopFailureFailsAndKeepsDirectory(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("the root refusal comes first")
	}
	tmp := t.TempDir()
	r := runDfCheck(t, append(append([]string{}, dfBase...), dfPg...),
		[]string{"STUB_FAIL=pg_ctl", "STUB_FAIL_ARG=stop", "TMPDIR=" + tmp}, "--db")
	require.Error(t, r.err)
	require.Contains(t, r.out, "fail db-stop")
	require.Contains(t, r.out, " 1 fail")
	require.Equal(t, 1, strings.Count(r.out, "fail db-stop"), "reported once, not again by the exit cleanup")
	lines := strings.Split(strings.TrimRight(r.out, "\n"), "\n")
	require.True(t, strings.HasPrefix(lines[len(lines)-1], "df-check: "), "the summary is the last line")
	dirs, err := filepath.Glob(filepath.Join(tmp, "df-db.*"))
	require.NoError(t, err)
	require.Len(t, dirs, 1, "the data directory of a still-running server is kept")
}

func TestDfCheck_DbToolsAreMandatoryWithDb(t *testing.T) {
	r := runDfCheck(t, append(append([]string{}, dfBase...), "initdb", "pg_ctl", "createdb"), nil, "--db")
	require.Error(t, r.err)
	require.Contains(t, r.out, "fail preflight (missing: psql)")
}

func TestDfCheck_ForbiddenReferencesAbsent(t *testing.T) {
	for _, f := range []string{"df-check.sh", "safety-check.sh"} {
		b, err := os.ReadFile(filepath.Join("..", "scripts", f))
		require.NoError(t, err)
		cmd := exec.Command("grep", "-cE",
			`(^|[^A-Za-z_.])\.env([^.A-Za-z_]|$)|providers\.json|\bdocker\b|\bsecurity\b|pbcopy|\bbrew\b`)
		cmd.Stdin = strings.NewReader(string(b))
		out, _ := cmd.Output()
		require.Equal(t, "0", strings.TrimSpace(string(out)), f)
	}
	b, err := os.ReadFile(filepath.Join("..", "scripts", "df-check.sh"))
	require.NoError(t, err)
	cmd := exec.Command("grep", "-cE", `npx [^-]`)
	cmd.Stdin = strings.NewReader(string(b))
	out, _ := cmd.Output()
	require.Equal(t, "0", strings.TrimSpace(string(out)))
}
