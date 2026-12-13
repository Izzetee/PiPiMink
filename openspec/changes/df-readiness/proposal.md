# Proposal: df-readiness

## Why

Further development of PiPiMink, PiPiMink 2.0 (issue #152) included, moves to Dark Factory (DF, v2026.12.2) as a DF
project: DF personas instead of the Pi team, tasks with delegation (coordinator → implementation → review), draft PRs on
`factory/task/<KEY>` branches. Today the repository assumes the owner's Pi team on a Mac: `AGENTS.md` names Pi skills,
an orchestrator, GO lines, the wiki and Penpot; the checks are a list of commands, some of them Mac- or Docker-bound;
there is no image a DF sandbox could run in; and the 2.0 plans were written for "a later autonomous build" without
saying who runs which task in which order, with checks that need a live database only the owner has. This change makes
the repository DF-ready: rules, persona and project documents, a sandbox image, one check command, and DF-fit OpenSpec
plans. Docs, tooling and OpenSpec only, no feature code.

## What Changes

- **`AGENTS.md`**: a new section "Dark Factory runs", harness-neutral (Claude Code and OpenCode; no Pi skill), with the
  flow OpenSpec change → draft PR → `scripts/df-check.sh` → `complete_task` → owner merge, and the prohibitions
  (secrets, guardrail paths, Mac-only tools, Docker daemon, Penpot, MCP and wiki in stage 1). The Pi team section stays
  valid for the owner's local sessions. The guardrail list gains the agent configuration files of the DF harnesses
  (`CLAUDE.md`, `.claude/`, `opencode.json(c)`, `.opencode/`, `.mcp.json`, `.dark-factory/`); the public text check
  accepts the persona commit addresses. New one-line `CLAUDE.md` imports `AGENTS.md` so Claude Code loads the same rules
  OpenCode reads natively.
- **`docs/df/personas.md`**: the `.pi/agents` team mapped to six DF personas (coordinator, planner, implementer,
  reviewer, security, a11y-reviewer) with description, harness, model proposal, delegation and system prompt outline;
  what stays with the Pi team (ux-designer, scribe) or the owner (arbiter).
- **`docs/df/project.md`**: the DF project proposal: key, repository, base branch, sandbox image, push checks (protected
  paths = guardrail paths, secret scan, blob size), hidden paths, branch and merge settings, egress hosts for Go, Node and
  (later) Rust builds; the forge credential stays open (owner addendum).
- **Sandbox image** `df/sandbox/Dockerfile`: `linux/amd64`, pinned `tag@digest` bases; git, bash, Go from the
  `toolchain` line of `go.mod` (1.27.5), Node 26 with npm, a C compiler for `-race`, PostgreSQL server binaries for live
  database tests, `golangci-lint`, `gitleaks`, `swag`, `markdownlint-cli2`, the OpenSpec CLI; no Rust and no Playwright
  in stage 1; non-root.
- **Workflow** `.github/workflows/df-sandbox.yml`: builds and scans the image on pull requests that change
  `df/sandbox/`, and on `main` pushes it to GHCR with SBOM, provenance and a keyless signature and writes the digest to
  the job summary. Actions pinned by SHA, least permissions, no `pull_request_target`.
- **One check command** `scripts/df-check.sh` (with the count-only `scripts/safety-check.sh`): console build, `gofmt`,
  `go vet`, `go test -short` (`--db`: full `go test ./...` against a throwaway local PostgreSQL), `go mod tidy -diff`,
  `golangci-lint` where installed, console lint, types and tests, markdownlint, `openspec validate --all --strict`,
  `gitleaks` where installed, secret grep and public text check. Runs in the sandbox and on a Mac; needs no `.env`, no
  Docker daemon and no host outside the egress list. A Go test keeps its patterns equal to `AGENTS.md`.
- **OpenSpec**: the eight open changes (`router-decision-api`, `gateway-catalog`, `routing-profiles`, `brand-2`,
  `console-2`, `release-2-0`, `gateway-auto-routing`, `router-core-rust`) revised for DF fitness per the findings in
  design.md (task size, explicit order, checks without a Mac, guardrail items in the Handoff, Penpot design gates as
  dependencies); `openspec/project.md` gets the DF roadmap with the order; two new ready changes from the backlog:
  `user-token-expiry` (default expiry for personal API tokens) and `console-api-tokens` (token management in the
  console, design-first).

## Capabilities

### New Capabilities

- `agent-rules`: the rules every coding agent harness (Pi, Claude Code, OpenCode in a DF sandbox) loads from the
  repository, the DF run flow, the guardrail paths and the accepted commit identities.
- `df-sandbox-image`: the pinned sandbox image a DF run works in and the workflow that builds, scans, publishes and signs
  it.
- `local-checks`: one command that runs the repository checks outside CI, with count-only safety checks.

### Modified Capabilities

- `ci-pipeline`: `ci-ok` aggregates the jobs of the CI workflow; the sandbox image workflow is a separate, non-required
  workflow.

## Impact

- Files: `AGENTS.md`, `CLAUDE.md` (new), `.pi/agents/*.md` (rules block: guardrail list only), `.pi/skills/run-iteration/SKILL.md`
  (guardrail count line only), `.github/workflows/df-sandbox.yml` (new), `df/sandbox/Dockerfile` and
  `df/sandbox/.trivyignore` (new), `scripts/df-check.sh` and `scripts/safety-check.sh` (new), `tests/df_rules_test.go`
  (new), `docs/df/personas.md` and `docs/df/project.md` (new), `openspec/project.md`, the eight open changes, two new
  changes.
- **Guardrail paths**: `AGENTS.md`, `CLAUDE.md` (guardrail after this change), `.pi/`, `.github/`. The work ships as
  three PRs (design D1): (a) guardrail, owner merge only, never on a GO line; (b) sandbox image, checks, DF docs; (c)
  OpenSpec. Owner decision Q1.
- Database schema: none. HTTP API: none. Environment variable names: none (the two new changes plan
  `USER_TOKEN_DEFAULT_TTL` and `USER_TOKEN_MAX_TTL` for later). `providers.json` fields: none.
- Docker image: the PiPiMink image is unchanged; a new, separate development image
  `ghcr.io/izzetee/pipimink-df-sandbox` (`linux/amd64`, not a release artifact, never deployed) is published from
  `main` when `df/sandbox/` changes.
- Owner side (Handoff): the DF project, personas, forge credential, egress rules and the GHCR package visibility.

## Out of scope

- Any feature code, including the two new changes and the 2.0 changes (they are planned and revised, not built).
- DF instance setup, credentials, network rules, cluster or registry settings (owner, outside this repository).
- Penpot or other MCP servers in DF (stage 1 has none); the design steps of `brand-2`, `console-2` and
  `console-api-tokens` stay owner-attended Pi sessions.
- Rust and Playwright in the sandbox image (the `router-core-rust` M1 change adds Rust when it needs it).
- A PostgreSQL service in CI (backlog), `govulncheck`, `zizmor` and `trivy` in the check command (CI runs them).
- Retiring the Pi team or changing its workflow beyond the guardrail list.
