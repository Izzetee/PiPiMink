# Dark Factory project proposal

What the owner configures in a Dark Factory (DF) instance to run PiPiMink work. Nothing here is a secret or a private
detail: the instance, its hosts and its credentials are the owner's and stay outside this repository. This file is
DF-protected: a DF run cannot change it, the Pi team changes it in an ordinary pull request. Personas are described in
[`personas.md`](personas.md); the rules every run follows are the section "Dark Factory runs" of
[`AGENTS.md`](../../AGENTS.md).

## Project fields

| Setting | Value |
| --- | --- |
| Key, name | `PPM`, PiPiMink (tasks `PPM-1`, ..., branches `factory/task/PPM-1`) |
| Repository, base branch | `https://github.com/Izzetee/PiPiMink.git`, `main` |
| Forge credential | open, owner decision (see below) |
| Sandbox image | `ghcr.io/izzetee/pipimink-df-sandbox@sha256:<digest>`; the digest comes from the job summary of the `DF Sandbox Image` run on `main`; no adapter command |
| Forge events | default (members with write access) when webhooks are set up; optional |
| Secret scan | mode `reject`: a finding never reaches the forge; a false positive becomes a code fix (test data is built at run time) |
| Blob size | 5 MiB, mode `reject` (the largest tracked file is about 1 MiB) |
| Linear history | off (the repository merges by squash) |
| Branch rewrites | with lease |
| Subtask merges | Parent agent: iterations merge into the coordinator's branch; `main` stays with the owner |
| Agent branches | `renovate/**` (Dependabot version updates are off; rule 7 of the delegation protocol applies) |

## Sandbox image

The image is built from `df/sandbox/Dockerfile` by the workflow `DF Sandbox Image` (`linux/amd64`): Go in the version of
`go.mod`, Node 26 with npm, PostgreSQL with libnss-wrapper, a C compiler for `go test -race`, `golangci-lint`,
`gitleaks`, `swag`, git, jq, python3, and the OpenSpec CLI and `markdownlint-cli2` from `df/sandbox/package-lock.json`.
It runs as UID 1000 by default; every tool, the throwaway database of `scripts/df-check.sh --db` included, also works
for an arbitrary non-root UID with `HOME` on a writable directory. It holds a pinned Rust toolchain (`cargo`, `clippy`,
`rustfmt`, no `rustup`) and no browser. During the router spike it also holds the two files of the model of variant b2
below `/opt/models/`.

The workflow scans the image with trivy in two runs (split gate, owner decision): a report-only run over the whole image
and a gate run that fails on fixable `HIGH` or `CRITICAL` findings in the Debian packages, the Go toolchain and the npm
tools of `/opt/df-tools`. The gate skips the third-party Go tool binaries (`gitleaks`, `golangci-lint`, `swag`; fixed by
a new release of the tool: Renovate tracks the `FROM tag@digest` of the first two, but not the `go install` pin of
`swag`, which is bumped by hand) and the npm bundled in the node base image, a deliberate exception (Node's own
distribution component; install scripts of lockfile packages already run code, for example `npm ci` of `web/console` in
`scripts/df-check.sh`, so a node-tar path traversal adds nothing there; the open case is unpacking an untrusted tarball
with `--ignore-scripts` or `npm pack`, which Dark Factory tasks do not do; registry entries carry integrity hashes; the
fix needs an npm major). The report-only run lists these findings in the job log and ends in one warning with their count; recheck the
bundled npm on each node base bump (a Renovate class C pull request). The Debian packages are upgraded at build time
(`apt-get upgrade`): the base image digest stays pinned, but the Debian packages float until the next Renovate base
bump, a deliberate break of reproducibility; the digest you pin is the one that was scanned and signed.

Verify the signature before pinning a digest (the identity pins the workflow file at `refs/heads/main`, because agent
branches live in the same repository):

```sh
cosign verify \
  --certificate-identity-regexp '(?i)^https://github\.com/izzetee/pipimink/\.github/workflows/df-sandbox\.yml@refs/heads/main$' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  ghcr.io/izzetee/pipimink-df-sandbox@sha256:<digest>
```

Also run `docker buildx imagetools inspect ghcr.io/izzetee/pipimink-df-sandbox@sha256:<digest>` and compare the digest
with the job summary. The GHCR package is private: DF needs a pull credential (owner step). An unsigned digest is never
pinned.

Only signed digests are used: run `cosign verify` as above before pinning, and pin the digest, never a tag. The first
publish run (49180653084) pushed the tags `main` and `sha-b64b25a` before its check, which failed, so that image is
unsigned: the next green publish moves `main`, but `sha-b64b25a` keeps pointing to the unsigned image until the owner
deletes that old package version in the GHCR package settings (an owner action; no workflow deletes anything). Since the
fix, the workflow adds tags only after the check and the signature.

### Extension rule

The first change that needs Playwright (`console-2` UI acceptance) extends the sandbox image as its first task (Rust is
in the image since 2027-01). That task edits only `df/sandbox/` (no guardrail path, but DF-protected,
so the Pi team or the owner makes it in an owner-reviewed pull request) with pinned versions and an extended version
check in the Dockerfile. The workflow rebuilds and publishes the image, and the owner pins the new digest here before
that change's DF tasks start. Playwright's browsers are installed at image build time on the CI runner, so the sandbox needs no new host.

## Push checks

Protected paths, mode `reject`, one glob per line. The list is the guardrail paths of `AGENTS.md` (root and nested
forms written out) plus the DF-only paths; `.dark-factory/**` is protected by DF itself.

```text
.pi/**
.github/**
.agents/**
.zed/**
openspec/config.yaml
docs/agents.md
.gitignore
.gitleaks.toml
.trivyignore
scripts/safety-check.sh
package.json
renovate.json
renovate.json5
.renovaterc
.renovaterc.json
.renovaterc.json5
CODEOWNERS
docs/CODEOWNERS
AGENTS.md
**/AGENTS.md
CLAUDE.md
**/CLAUDE.md
.gitattributes
**/.gitattributes
.gitleaksignore
**/.gitleaksignore
*.local.*
**/*.local.*
.claude/**
**/.claude/**
.opencode/**
**/.opencode/**
opencode.json
**/opencode.json
opencode.jsonc
**/opencode.jsonc
.mcp.json
**/.mcp.json
df/**
docs/df/**
scripts/df-check.sh
```

`*.local.*` covers the `.local.md` variants of the instruction files (the same pattern `.gitignore` already ignores).
`package.json` is meant for the repository root only: `web/console/package.json` and `df/sandbox/package.json` are
not guardrail paths (the second is DF-protected through `df/**`).

Owner check once after the setup, because the glob dialect is the instance's: a test push of `CLAUDE.md`,
`web/x/CLAUDE.md` and `package.json` is rejected, a test push of `web/console/package.json` is not. The same check
with case variants (`Claude.md`, `.Claude/settings.json`, `.PI/x`, `Scripts/safety-check.sh`, `Agents.md`): the
guardrail count of `AGENTS.md` is case-insensitive (case-insensitive disks), so if DF accepts a case variant, turn on
case-insensitive matching for the protected globs, or do not run DF on this project.

Hidden paths: none. `.pi/**` holds the instructions of the Pi team, not of DF personas, but a test reads its agent files,
so hiding it fails `go test`. It stays unpushable through the protected paths.

The scripts the personas run for their own checks are `scripts/df-check.sh` (DF-protected) and
`scripts/safety-check.sh` (guardrail): an agent cannot weaken either.

## Egress contract (stage 1)

One list; the `local-checks` spec, the project rules and this file say the same. Project scope, port 443:

| Host | For |
| --- | --- |
| `proxy.golang.org` | Go modules (`GOPROXY`, no direct fallback) |
| `sum.golang.org` | Go checksum database |
| `registry.npmjs.org` | `npm ci`, lockfile updates; the lockfiles resolve only to this host |
| `index.crates.io` | index of the Rust crates for `cargo build`, `cargo test` and `cargo clippy` with `--locked` |
| `static.crates.io` | download of these crates |

No other host. Not needed: GitHub (Git goes through the Git proxy; CI is read through DF tools), model provider hosts
(the gateway's inference endpoint), container registries (DF pulls the image).

- **Rule for any further host**: a general-purpose storage or CDN host is added only when a run proves it necessary
  (the traffic page shows the blocked host and the check that needed it), then in project scope, documented here as a
  general-purpose host with the check that needs it, and with the harness auto-update off.
- **Known candidate**: the Go module proxy can redirect a module download to a storage host of its operator;
  `go mod tidy -diff` needs the test dependencies of dependencies, which a cold cache has not downloaded yet. If the
  first cold-cache run shows `fail go-mod-tidy` because of a blocked storage host, that is the proof the rule asks for.
- **Cargo hosts**: exactly the two of the table, allowed since 2027-01 for `router-decision-api`; no `crates.io` web host
  and no `github.com`, so a git dependency fails.
- Harness telemetry hosts get instance deny rules (owner).

## Forge credential: open, owner decision

The DF plan addendum decides; this file lists the options and what each can do, and prescribes none.

- **A GitHub App installed on this repository only**: short-lived tokens and fine-grained permissions. What DF uses:
  Contents, Pull requests and Issues read/write (draft PRs, comments, `merge_subtask_pr` into task branches), Metadata
  read, Checks, Actions and Commit statuses read (CI reads). What it does not use: Workflows, Administration, Secrets,
  Environments, Packages, Actions write. Whether the app sits in a bypass list decides whether it can pass branch
  protection. Contents write can create `v*` tags, which is a release (a tag push starts the release workflow) unless a
  tag ruleset or the Git proxy rejects tag refs.
- **A fine-grained token of a separate machine user with write access**: simpler to set up; a long-lived token the owner
  rotates; whether such a token can reach a repository of a personal account is to be checked on GitHub. With write
  access it can create `v*` tags, which is a release unless a tag ruleset or the Git proxy rejects tag refs.
- **The owner's own token**: simplest; it is an admin identity that can bypass branch protection, and its comments and
  merges look like the owner's own. It can create `v*` tags, which is a release unless a tag ruleset or the Git proxy
  rejects tag refs.

## Branch protection and tags: open, owner decision

Agent commits on a Renovate pull request with auto-merge could reach `main` without review (rule 7 of the delegation
protocol asks the owner first). "Require approvals: at least 1" together with "Dismiss stale pull request approvals when
new commits are pushed" and "Require approval of the most recent reviewable push" would stop that, but it also blocks
the owner's own pull requests (Pi team, guardrail changes) unless he keeps an admin bypass or the approval requirement
binds only the DF app's pull requests. Alternatives: no required approval, relying on rule 7 and on class-A auto-merge
staying limited to test and lint tooling; or no auto-merge on branches agents touch. A tag ruleset that lets only the
owner create `v*` tags is a further option, since tag pushes start the release workflow. Until decided, no DF task
starts on a Renovate branch whose pull request may auto-merge, and no DF project is connected with a credential that can
create tags unless a tag ruleset or the Git proxy rejects tag refs.

## First steps

1. The owner merges the pull request that adds this file and the sandbox image; the `DF Sandbox Image` run on `main`
   publishes the image; verify it as above and pin the digest.
2. Configure model providers for the capability tiers of `personas.md`, the six personas (harness `opencode`), this
   project (key `PPM`, the settings above) and the three egress rules.
3. Pilot: the change `user-token-expiry` (one pull request, size S) on an empty task volume with only the three egress
   hosts. Confirm that `scripts/df-check.sh` reports `0 fail` on the cold cache and that the traffic page shows no blocked
   host, and note what DF writes into the first draft PR title and body. Record both results in this file.
4. Before every merge of a DF pull request the owner checks it the way CI does, with the copy of the script on
   `origin/main`, never the branch's own copy (a DF branch cannot change `scripts/safety-check.sh`, but a human branch
   can): first the guardrail count command of `AGENTS.md`, copied exactly, with `<base>` = `origin/main` and `<head>` = the
   branch (a number above `0` means owner merge only, and the branch is not checked out before he has read the file
   list):

   ```sh
   git diff -z --no-renames --name-only origin/main...<branch> | tr '\0' '\n' | grep -ciE '^(\.pi/|\.github/|\.agents/|\.zed/|\.dark-factory/|openspec/config\.yaml$|docs/agents\.md$|\.gitignore$|\.gitleaks\.toml$|\.trivyignore$|scripts/safety-check\.sh$|package\.json$|renovate\.json5?$|\.renovaterc(\.json5?)?$|(docs/)?CODEOWNERS$)|(^|/)((AGENTS|CLAUDE)(\.local)?\.md$|\.gitattributes$|\.gitleaksignore$|\.claude/|\.opencode/|opencode\.jsonc?$|\.mcp\.json$)'
   ```

   then, with his git-ignored `.public-check.local.txt` that knows the private names the sandbox cannot,
   `git show origin/main:scripts/safety-check.sh | bash -s -- --base origin/main`.
