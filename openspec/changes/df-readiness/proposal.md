# Proposal: df-readiness

## Why

Further development of PiPiMink, PiPiMink 2.0 (issue #152) included, moves to Dark Factory (DF, v2026.12.2) as a DF
project: DF personas instead of the Pi team, tasks with delegation (coordinator → implementation → review), draft PRs on
`factory/task/<KEY>` branches. Today the repository assumes the owner's Pi team on a Mac: `AGENTS.md` names Pi skills,
an orchestrator, GO lines, the wiki and Penpot; the checks are a list of commands, some of them Mac- or Docker-bound;
the public text check runs nowhere outside an agent's own shell; the guardrail list covers root files only; there is no
image a DF sandbox could run in; and the 2.0 plans were written for "a later autonomous build" without saying who runs
which task in which order, with checks that need a live database only the owner has. DF also pushes every turn and a
snapshot of uncommitted files to the public forge, so private details must be kept out earlier than today. This change
makes the repository DF-ready: rules, enforcement, persona and project documents, a sandbox image, one check command,
and DF-fit OpenSpec plans. Docs, tooling and OpenSpec only, no feature code.

## What Changes

- **`AGENTS.md`**: a new section "Dark Factory runs", harness-neutral (every persona runs OpenCode; no Pi skill): the flow
  OpenSpec change → draft PR → checks → `complete_task` → owner merge, a completion gate per role (PR owner, reviewer,
  coordinator), public text hygiene for turn and WIP pushes (check before each commit, scratch outside the worktree,
  `--text` on every posted text, no remote URL or instance names), the prohibitions (secrets, guardrail and DF-protected
  paths, Mac-only tools, Docker daemon, Penpot, MCP and wiki in stage 1, no owner approval lines written by agents, no
  task on an auto-merging Renovate branch). The Pi team sections stay valid for the owner's local sessions. The
  guardrail list gains agent instruction files at any depth, the configuration of Claude Code, OpenCode, Dark Factory,
  `.agents/` and `.zed/`, root Renovate configs, `.gitleaks.toml`, `.trivyignore`, `scripts/safety-check.sh` and
  `CODEOWNERS` (also in the Pi rules blocks and the `run-iteration` count line); the public text check accepts persona
  commit addresses (`<handle>@dark-factory.localhost`) and checks author names; the identity rule keeps the Pi team and
  humans noreply-only; the release sentence names the sandbox image.
- **CI**: new job `Public Text Check` in `ci.yml` (part of `ci-ok`) runs the base branch's `scripts/safety-check.sh` on
  every PR (diff; for same-repository PRs also commits, author emails and names), counts only.
- **`scripts/safety-check.sh`** (guardrail): count-only secret, private-address, email and local-names checks on the
  branch diff, the staged diff, commits, author identities and text files; a Go test keeps its patterns equal to
  `AGENTS.md`.
- **`scripts/df-check.sh`**: console build, `gofmt`, `go vet`, `go test -short` (`--db`: full `go test ./...` against a
  throwaway local PostgreSQL for any UID), `go mod tidy -diff`, `golangci-lint`, console lint, types and tests,
  markdownlint, `openspec validate --all --strict`, `gitleaks`, safety checks. Missing mandatory tools fail; only the
  tools `AGENTS.md` calls optional are skipped. Runs in the sandbox and on a Mac; no `.env`, no Docker daemon, no host
  outside the three-host egress contract.
- **Sandbox image** `df/sandbox/Dockerfile`: `linux/amd64`, pinned `tag@digest` bases; git, bash, Go from the
  `toolchain` line of `go.mod` (1.27.5), Node 26 with npm, a C compiler for `-race`, PostgreSQL with libnss-wrapper,
  `golangci-lint`, `gitleaks`, `swag`; the OpenSpec CLI and `markdownlint-cli2` from `df/sandbox/package-lock.json`
  (`npm ci --ignore-scripts`); no Rust and no Playwright in stage 1; non-root.
- **Workflow** `.github/workflows/df-sandbox.yml`: builds, smokes (database as UID 1000 and an arbitrary UID) and scans
  the image on PRs that change `df/sandbox/` or the workflow; on `main` (ref-guarded, no cache, no build record) pushes the
  scanned build to GHCR by digest with SBOM and provenance, checks it against the scan, signs it keyless, only then adds
  the tags and writes the digest to the job summary. The trivy scan is a
  split gate: report-only for the third-party Go tool binaries and the npm bundled in the node base image, a failing gate
  for everything else. Scan exceptions in `.github/df-sandbox.trivyignore`.
- **`docs/df/personas.md`**: the `.pi/agents` team mapped to six DF personas (coordinator, planner, implementer,
  reviewer, security, a11y-reviewer), all on the harness `opencode`, each with description, capability tier (no model is
  pinned in the repository), delegation and system prompt outline; what stays with the Pi team (ux-designer, scribe) or
  the owner (arbiter).
- **`docs/df/project.md`**: the DF project proposal: key, repository, base branch, sandbox image and its cosign identity,
  push checks (protected paths = guardrail paths plus `df/**`, `docs/df/**`, `scripts/df-check.sh`; secret scan
  `reject`; blob size), hidden paths, branch and merge settings, the egress contract (Go proxy, Go checksum database, npm
  registry; Cargo hosts later); the rule that the first change needing Rust or Playwright extends the image as its first
  task; the forge credential and the branch-protection and tag settings as open owner decisions with options and
  considerations.
- **OpenSpec**: the eight open changes (`router-decision-api`, `gateway-catalog`, `routing-profiles`, `brand-2`,
  `console-2`, `release-2-0`, `gateway-auto-routing`, `router-core-rust`) revised for DF fitness per the findings in
  design.md (task size, explicit order, checks without a Mac, owner items for guardrail and DF-protected edits, Penpot
  design gates read from `origin/main`); `openspec/project.md` gets the DF roadmap; two new ready changes from the
  backlog: `user-token-expiry` (default expiry for personal API tokens) and `console-api-tokens` (token management in
  the console, design-first).

## Capabilities

### New Capabilities

- `agent-rules`: the rules every coding agent harness (Pi, OpenCode in a DF sandbox, any other harness) loads from the
  repository, the DF run flow and completion gates, public text hygiene, the guardrail paths and the accepted commit
  identities.
- `df-sandbox-image`: the pinned sandbox image a DF run works in and the workflow that builds, scans, publishes and signs
  it.
- `local-checks`: one command that runs the repository checks outside CI, with count-only safety checks.

### Modified Capabilities

- `ci-pipeline`: `ci-ok` aggregates the jobs of the CI workflow, now including `Public Text Check`; the sandbox image
  workflow is a separate, non-required workflow; same-repository agent branches keep read-only job scopes.

## Impact

- Files: the plan (`openspec/changes/df-readiness/`), `AGENTS.md`, `.pi/agents/*.md` (rules block: guardrail list only),
  `.pi/skills/run-iteration/SKILL.md` (guardrail count line only), `.github/workflows/ci.yml` (one job),
  `.github/BRANCH_PROTECTION.md` (job list), `.github/workflows/df-sandbox.yml` and `.github/df-sandbox.trivyignore`
  (new), `scripts/safety-check.sh` and `scripts/df-check.sh` (new), `tests/df_rules_test.go` and
  `tests/df_check_test.go` (new), `df/sandbox/Dockerfile`, `df/sandbox/package.json` and `df/sandbox/package-lock.json`
  (new), `docs/df/personas.md` and `docs/df/project.md` (new), `openspec/project.md`, the eight open changes, two new
  changes.
- **Guardrail paths**: `AGENTS.md`, `.pi/`, `.github/`, `scripts/safety-check.sh` (the last one becomes guardrail with
  this change). The work ships as three PRs (design D1, plan gate Q1): (a) the plan, rules and enforcement, owner merge
  only, never on a GO line; (b) sandbox image, check command, DF docs (DF-protected paths); (c) OpenSpec.
- Database schema: none. HTTP API: none. Environment variable names: none (the two new changes plan
  `USER_TOKEN_DEFAULT_TTL` and `USER_TOKEN_MAX_TTL` for later). `providers.json` fields: none.
- Docker image: the PiPiMink image is unchanged; a new, separate development image
  `ghcr.io/izzetee/pipimink-df-sandbox` (`linux/amd64`, not a release artifact, never deployed) is published from
  `main` when `df/sandbox/` changes.
- CI: one more required job inside `ci-ok`; a PR with a private address or a non-allowed address in its diff now fails.
- Owner side (Handoff): the DF project, personas and egress rules, the GHCR package visibility, the local names file;
  open owner decisions: the forge credential and the branch-protection and tag settings.

## Out of scope

- Any feature code, including the two new changes and the 2.0 changes (they are planned and revised, not built).
- DF instance setup, credentials, network rules, cluster or registry settings, repository settings (owner, outside this
  repository).
- Penpot or other MCP servers in DF (stage 1 has none); the design steps of `brand-2`, `console-2` and
  `console-api-tokens` stay owner-attended Pi sessions.
- Rust and Playwright in the sandbox image (the `router-core-rust` M1 change adds Rust when it needs it).
- A PostgreSQL service in CI (backlog), `govulncheck`, `zizmor` and `trivy` in the check command (CI runs them).
- Retiring the Pi team or changing its workflow beyond the guardrail list.
