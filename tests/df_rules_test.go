package tests

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

// Drift tests for the agent rules of AGENTS.md and the scripts that enforce them. Test data that looks like a secret,
// an address or an internal host name is assembled at run time, so the branch diff passes the checks it tests.

func rootFile(t *testing.T, name string) string {
	t.Helper()
	return readFile(t, filepath.Join("..", name))
}

// section returns the lines under "## <heading>" up to the next "## " heading (subsections included).
func section(md, heading string) string {
	var out []string
	in := false
	for _, l := range strings.Split(md, "\n") {
		if strings.HasPrefix(l, "## ") {
			in = l == "## "+heading
			continue
		}
		if in {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// grepStdin runs the real grep with args on stdin and returns the trimmed output (grep exits 1 on a zero count).
func grepStdin(t *testing.T, stdin string, args ...string) string {
	t.Helper()
	cmd := exec.Command("grep", args...)
	cmd.Stdin = strings.NewReader(stdin)
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}

// quotedPattern returns the single-quoted argument after the given prefix on the one line of md that holds it.
func quotedPattern(t *testing.T, md, lineMarker, prefix string) string {
	t.Helper()
	var found []string
	for _, l := range strings.Split(md, "\n") {
		if !strings.Contains(l, lineMarker) {
			continue
		}
		i := strings.LastIndex(l, prefix+"'")
		require.GreaterOrEqual(t, i, 0, l)
		p := l[i+len(prefix)+1:]
		found = append(found, strings.TrimSuffix(p, "'"))
	}
	require.Len(t, found, 1, lineMarker)
	return found[0]
}

func TestSafetyPatternsEqualAgents(t *testing.T) {
	agents := rootFile(t, "AGENTS.md")
	script := rootFile(t, "scripts/safety-check.sh")
	re := regexp.MustCompile(`grep\s+-[a-zA-Z]*E[a-zA-Z]*\s+(?:--\s+)?'([^']*)'`)
	n := 0
	for _, sec := range []string{"Public repository", "Checks before reporting"} {
		for _, m := range re.FindAllStringSubmatch(section(agents, sec), -1) {
			if utf8.RuneCountInString(m[1]) < 10 {
				continue
			}
			n++
			require.Contains(t, script, m[1], "pattern of AGENTS.md missing in scripts/safety-check.sh")
		}
	}
	require.GreaterOrEqual(t, n, 6, "too few patterns found; did the section layout change?")
}

// guardrailCount runs the count command's grep with -i (the command of AGENTS.md is case-insensitive).
func guardrailCount(t *testing.T, pattern string, paths ...string) string {
	return grepStdin(t, strings.Join(paths, "\n")+"\n", "-ciE", pattern)
}

func TestGuardrailCountPattern(t *testing.T) {
	agents := rootFile(t, "AGENTS.md")
	pattern := quotedPattern(t, agents, "tr '\\0' '\\n' | grep -ciE", "grep -ciE ")
	local := ".local" // the .local.md variants are built at run time
	counted := []string{
		"CLAUDE.md", "web/console/CLAUDE.md", "internal/AGENTS.md", "CLAUDE" + local + ".md",
		"cmd/server/AGENTS" + local + ".md", ".claude/settings.json", "web/.claude/skills/x/SKILL.md",
		"opencode.json", "docs/opencode.jsonc", ".opencode/agent/x.md", "web/.opencode/command/x.md", ".mcp.json",
		"tests/.mcp.json", ".dark-factory/config.toml", ".agents/skills/x/SKILL.md", ".zed/settings.json",
		"renovate.json", "renovate.json5", ".renovaterc", ".renovaterc.json", ".renovaterc.json5", "package.json",
		".gitleaks.toml", ".trivyignore", "scripts/safety-check.sh", "CODEOWNERS", "docs/CODEOWNERS",
	}
	require.Len(t, counted, 27)
	require.Equal(t, "27", guardrailCount(t, pattern, counted...))
	require.Equal(t, "6", guardrailCount(t, pattern, "AGENTS.md", ".pi/agents/x.md", ".github/workflows/ci.yml",
		"openspec/config.yaml", "docs/agents.md", ".gitignore"))
	require.Equal(t, "2", guardrailCount(t, pattern, ".gitattributes", "web/console/.gitattributes", "docs/gitattributes.md"))
	require.Equal(t, "2", guardrailCount(t, pattern, ".gitleaksignore", "web/.gitleaksignore", "docs/gitleaks.md"))
	// A case-insensitive disk lets a path come back in another case.
	require.Equal(t, "4", guardrailCount(t, pattern, ".PI/agents/x.md", "Agents.md", ".Claude/settings.json", "Scripts/safety-check.sh"))
	require.Equal(t, "2", guardrailCount(t, pattern, "CODEOWNERS", "docs/CODEOWNERS", "internal/CODEOWNERS"))
	require.Equal(t, "0", guardrailCount(t, pattern, "docs/df/project.md", "df/sandbox/Dockerfile",
		"df/sandbox/package.json", "scripts/df-check.sh", "web/console/package.json", "tests/df_rules_test.go"))
}

func TestPiRulesBlocksListGuardrailPaths(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", ".pi", "agents", "*.md"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	blocks := map[string]bool{}
	for _, f := range files {
		md := readFile(t, f)
		i, j := strings.Index(md, "rules:start"), strings.Index(md, "rules:end")
		require.True(t, i >= 0 && j > i, f)
		block := md[i:j]
		blocks[block] = true
		for _, p := range []string{"CLAUDE.md", ".opencode/", ".agents/", ".zed/", ".gitattributes", ".gitleaksignore", "scripts/safety-check.sh", "docs/CODEOWNERS"} {
			require.Contains(t, block, p, f)
		}
	}
	require.Len(t, blocks, 1, "the rules blocks must stay byte-identical")
}

func TestCommitIdentityPatterns(t *testing.T) {
	agents := rootFile(t, "AGENTS.md")
	author := quotedPattern(t, agents, "--format='%ae'", "grep -cvE ")
	committer := quotedPattern(t, agents, "--format='%ce'", "grep -cvE ")

	persona := "coordinator@" + "dark-factory.localhost"
	noreply := "1+dev@users." + "noreply.github.com"
	other := "someone@" + "other.example.dev"
	github := "noreply@" + "github.com"

	require.Equal(t, "1", grepStdin(t, strings.Join([]string{persona, noreply, other}, "\n")+"\n", "-cvE", author))
	require.Equal(t, "1", grepStdin(t, github+"\n", "-cvE", author), "GitHub's committer address is no author")
	require.Equal(t, "0", grepStdin(t, github+"\n"+persona+"\n"+noreply+"\n", "-cvE", committer))
	require.Equal(t, "1", grepStdin(t, other+"\n", "-cvE", committer))
}

func TestDarkFactorySection(t *testing.T) {
	agents := rootFile(t, "AGENTS.md")
	require.Equal(t, 1, strings.Count(agents, "\n## Dark Factory runs\n"))
	sec := section(agents, "Dark Factory runs")
	count := func(pattern string) int {
		n := 0
		for _, l := range strings.Split(sec, "\n") {
			if regexp.MustCompile(pattern).MatchString(l) {
				n++
			}
		}
		return n
	}
	require.Equal(t, 0, count(`/skill:|\.pi/skills|contact_supervisor|run-iteration|design-iteration`))
	for pattern, min := range map[string]int{
		`factory/task/|set_task_title|update_pull_request|pull_request_template|openspec validate`: 5,
		`scripts/df-check\.sh|read_ci_status|head SHA|delegation summary`:                          4,
		`attached PR|comment_on_pull_request|one PR comment`:                                       2,
		`safety-check\.sh --only staged|mktemp|WIP|outside the worktree`:                           4,
		`--only text|complete_task|create_task|remote URL|origin check`:                            5,
		`merge_subtask_pr|into .main.|design: approved`:                                            3,
		`\.env|providers\.json|guardrail|git identity|auto-merge`:                                  5,
		`pbcopy|Docker daemon|Penpot|MCP|network-access|outside`:                                   6,
	} {
		require.GreaterOrEqual(t, count(pattern), min, pattern)
	}
	require.GreaterOrEqual(t, strings.Count(agents, "dark-factory"), 2)
}

// safetyRepo is a throwaway repository with a base commit on "main" and the branch "topic" checked out.
type safetyRepo struct {
	t   *testing.T
	dir string
}

func (r safetyRepo) git(env []string, args ...string) {
	r.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	cmd.Env = append([]string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + r.dir, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
	}, env...)
	out, err := cmd.CombinedOutput()
	require.NoError(r.t, err, string(out))
}

// commit writes the file and commits it with the given identities (name, email for author and committer).
func (r safetyRepo) commit(file, content, an, ae, cn, ce string) {
	r.t.Helper()
	require.NoError(r.t, os.WriteFile(filepath.Join(r.dir, file), []byte(content+"\n"), 0o644))
	env := []string{"GIT_AUTHOR_NAME=" + an, "GIT_AUTHOR_EMAIL=" + ae, "GIT_COMMITTER_NAME=" + cn, "GIT_COMMITTER_EMAIL=" + ce}
	r.git(env, "add", file)
	r.git(env, "commit", "-q", "-m", "change "+file)
}

func newSafetyRepo(t *testing.T) safetyRepo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	r := safetyRepo{t: t, dir: t.TempDir()}
	r.git(nil, "init", "-q")
	r.git(nil, "symbolic-ref", "HEAD", "refs/heads/main")
	noreply := "1+dev@users." + "noreply.github.com"
	r.commit("base.txt", "base", "Dev", noreply, "Dev", noreply)
	r.git(nil, "checkout", "-q", "-b", "topic")
	return r
}

func (r safetyRepo) run(args ...string) (string, error) {
	r.t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "scripts", "safety-check.sh"))
	require.NoError(r.t, err)
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Dir = r.dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + r.dir, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err = cmd.Run()
	return buf.String(), err
}

func TestSafetyCheck_CleanBranch(t *testing.T) {
	r := newSafetyRepo(t)
	noreply := "1+dev@users." + "noreply.github.com"
	r.commit("a.txt", "plain text", "Dev", noreply, "Dev", noreply)
	out, err := r.run("--base", "main", "--only", "diff,commits")
	require.NoError(t, err, out)
	require.NotContains(t, out, "fail")
}

func TestSafetyCheck_SecretCountedNotShown(t *testing.T) {
	r := newSafetyRepo(t)
	noreply := "1+dev@users." + "noreply.github.com"
	secret := "gh" + "p_" + strings.Repeat("a", 8)
	r.commit("a.txt", "token "+secret, "Dev", noreply, "Dev", noreply)
	out, err := r.run("--base", "main", "--only", "diff")
	require.Error(t, err)
	require.Contains(t, out, "fail secret-diff 1")
	require.NotContains(t, out, secret)
}

func TestSafetyCheck_PrivateAuthorNameCounted(t *testing.T) {
	r := newSafetyRepo(t)
	noreply := "1+dev@users." + "noreply.github.com"
	name := "ci-box." + "internal"
	r.commit("a.txt", "plain text", name, noreply, "Dev", noreply)
	out, err := r.run("--base", "main", "--only", "commits")
	require.Error(t, err)
	require.Contains(t, out, "fail author-name 1")
	require.NotContains(t, out, name)
}

func TestSafetyCheck_GitHubCommitterAcceptedAsCommitterOnly(t *testing.T) {
	r := newSafetyRepo(t)
	noreply := "1+dev@users." + "noreply.github.com"
	github := "noreply@" + "github.com"
	r.commit("a.txt", "plain text", "Dev", noreply, "GitHub", github)
	out, err := r.run("--base", "main", "--only", "commits")
	require.NoError(t, err, out)
	require.Contains(t, out, "ok author-email")
	require.Contains(t, out, "ok committer-email")

	r.commit("b.txt", "plain text", "GitHub", github, "GitHub", github)
	out, err = r.run("--base", "main", "--only", "commits")
	require.Error(t, err)
	require.Contains(t, out, "fail author-email 1")
	require.Contains(t, out, "ok committer-email")
}

func TestSafetyCheck_PersonaAddressAccepted(t *testing.T) {
	r := newSafetyRepo(t)
	persona := "implementer@" + "dark-factory.localhost"
	r.commit("a.txt", "plain text", "Implementer", persona, "Implementer", persona)
	out, err := r.run("--base", "main", "--only", "commits")
	require.NoError(t, err, out)
}

func TestSafetyCheck_PersonalAuthorAddressCounted(t *testing.T) {
	r := newSafetyRepo(t)
	noreply := "1+dev@users." + "noreply.github.com"
	own := "someone@" + "other.example.dev"
	r.commit("a.txt", "plain text", "Dev", own, "Dev", noreply)
	out, err := r.run("--base", "main", "--only", "commits")
	require.Error(t, err)
	require.Contains(t, out, "fail author-email 1")
	require.NotContains(t, out, own)
}

func TestSafetyCheck_StagedAndTextAndMissingBase(t *testing.T) {
	r := newSafetyRepo(t)
	addr := "192." + "168.0.1"
	require.NoError(t, os.WriteFile(filepath.Join(r.dir, "s.txt"), []byte("host "+addr+"\n"), 0o644))
	r.git(nil, "add", "s.txt")
	out, err := r.run("--only", "staged")
	require.Error(t, err)
	require.Contains(t, out, "fail private-staged 1")
	require.NotContains(t, out, addr)

	require.NoError(t, os.WriteFile(filepath.Join(r.dir, "pr.md"), []byte("see "+addr+"\n"), 0o644))
	out, err = r.run("--only", "text", "--text", "pr.md")
	require.Error(t, err)
	require.Contains(t, out, "fail private-text 1")

	out, err = r.run("--base", "does-not-exist", "--only", "diff")
	require.Error(t, err)
	require.Contains(t, out, "--base")
}

func TestSafetyCheck_FailsClosed(t *testing.T) {
	r := newSafetyRepo(t)
	noreply := "1+dev@users." + "noreply.github.com"
	r.commit("a.txt", "plain text", "Dev", noreply, "Dev", noreply)

	// A failing git source is an error, never an "ok".
	realGit, err := exec.LookPath("git")
	require.NoError(t, err)
	stub := t.TempDir()
	wrapper := "#!/bin/bash\nfor a in \"$@\"; do [ \"$a\" = diff ] && exit 1; done\nexec " + realGit + " \"$@\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(stub, "git"), []byte(wrapper), 0o755))
	script, err := filepath.Abs(filepath.Join("..", "scripts", "safety-check.sh"))
	require.NoError(t, err)
	cmd := exec.Command("bash", script, "--base", "main", "--only", "diff")
	cmd.Dir = r.dir
	cmd.Env = []string{"PATH=" + stub + ":" + os.Getenv("PATH"), "HOME=" + r.dir, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}
	out, err := cmd.CombinedOutput()
	require.Error(t, err)
	require.Contains(t, string(out), "fail secret-diff error")
	require.NotContains(t, string(out), "ok ")

	// Outside a repository the staged check fails too.
	cmd = exec.Command("bash", script, "--only", "staged")
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + cmd.Dir, "GIT_CEILING_DIRECTORIES=" + filepath.Dir(cmd.Dir), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}
	out, err = cmd.CombinedOutput()
	require.Error(t, err)
	require.Contains(t, string(out), "fail secret-staged error")
	require.NotContains(t, string(out), "ok ")

	// A wrong group, and the text group without a file, run no check and exit 2.
	for _, args := range [][]string{{"--only", "dif"}, {"--only", "diff,texts"}, {"--only", ","}, {"--only", " diff "}, {"--only", "diff,,staged"}, {"--only", "diff,"}, {"--only", " "}, {"--only", "text"}, {"--only", "staged", "--text", "x"}} {
		out, err := r.run(append([]string{"--base", "main"}, args...)...)
		var ee *exec.ExitError
		require.ErrorAs(t, err, &ee, out)
		require.Equal(t, 2, ee.ExitCode(), out)
		require.NotContains(t, out, "ok ")
	}
}

func TestSafetyCheck_AttributesAndConfigCannotHideLines(t *testing.T) {
	r := newSafetyRepo(t)
	noreply := "1+dev@users." + "noreply.github.com"
	addr := "192." + "168.0.1"
	require.NoError(t, os.WriteFile(filepath.Join(r.dir, ".gitattributes"), []byte("* -diff\n"), 0o644))
	r.git(nil, "add", ".gitattributes")
	r.git(nil, "config", "color.ui", "always")
	r.commit("a.txt", "host "+addr, "Dev", noreply, "Dev", noreply)
	out, err := r.run("--base", "main", "--only", "diff")
	require.Error(t, err)
	require.Contains(t, out, "fail private-diff 1")
	require.NotContains(t, out, addr)
}

func TestSafetyCheck_BinaryFileDoesNotBlindLaterLines(t *testing.T) {
	r := newSafetyRepo(t)
	noreply := "1+dev@users." + "noreply.github.com"
	addr := "192." + "168.0.1"
	mail := "someone@" + "other.example.dev"
	// The binary file sorts first in the diff; NUL and invalid UTF-8 must not hide the later text lines.
	require.NoError(t, os.WriteFile(filepath.Join(r.dir, "a.bin"), []byte("\x89PNG\x00\x00\xff\xfe\x00data\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(r.dir, "b.txt"), []byte("host "+addr+"\nmail "+mail+"\n"), 0o644))
	r.git(nil, "add", "a.bin", "b.txt")
	r.git([]string{"GIT_AUTHOR_NAME=Dev", "GIT_AUTHOR_EMAIL=" + noreply, "GIT_COMMITTER_NAME=Dev", "GIT_COMMITTER_EMAIL=" + noreply}, "commit", "-q", "-m", "binary first")
	out, err := r.run("--base", "main", "--only", "diff")
	require.Error(t, err)
	require.Contains(t, out, "fail private-diff 1")
	require.Contains(t, out, "fail email-diff 1")
	require.NotContains(t, out, addr)
	require.NotContains(t, out, mail)
}

func TestSafetyCheck_OnlyListIsExact(t *testing.T) {
	r := newSafetyRepo(t)
	out, err := r.run("--base", "main", "--only", "diff,commits")
	require.NoError(t, err, out)
	out, err = r.run("--base", "main", "--only", "staged,diff")
	require.NoError(t, err, out)
}

func TestCIRunsSafetyCheckWithoutPatterns(t *testing.T) {
	ci := rootFile(t, ".github/workflows/ci.yml")
	require.GreaterOrEqual(t, strings.Count(ci, "safety-check.sh"), 1)
	agents := rootFile(t, "AGENTS.md")
	re := regexp.MustCompile(`grep\s+-[a-zA-Z]*E[a-zA-Z]*\s+(?:--\s+)?'([^']*)'`)
	for _, sec := range []string{"Public repository", "Checks before reporting"} {
		for _, m := range re.FindAllStringSubmatch(section(agents, sec), -1) {
			if utf8.RuneCountInString(m[1]) >= 10 {
				require.NotContains(t, ci, m[1])
			}
		}
	}
	require.Equal(t, 1, strings.Count(ci, ": write"), "only security-events: write of the CodeQL job")
}
