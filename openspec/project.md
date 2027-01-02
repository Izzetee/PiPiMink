# Project: PiPiMink

PiPiMink is an open-source Go HTTP service that routes each prompt to the LLM most likely to give the best output for
it. In proxy mode a meta-model reasons over capability tags that every model wrote about itself and picks the model; the
prompt is then forwarded to it. Version 2.0 adds a router, a small Rust service that answers an AI gateway's callout
from memory by PiPiMink's own benchmark scores (planned, `router-decision-api`). It speaks OpenAI-compatible APIs, the
OpenAI Responses API and Anthropic natively, and offers OpenAI- and Ollama-compatible endpoints plus a React admin
console. The user-facing description is `README.md` and `SETUP.md`; the project context for agents is `AGENTS.md`.

## Stack

| Part | Path | Technology | Checks |
| --- | --- | --- | --- |
| Service | `main.go`, `cmd/server/`, `internal/` | Go (`go` line of `go.mod`), `gorilla/mux` handlers, interface-driven dependencies (`cmd/server/interfaces.go`), Swagger in `docs/` | `gofmt -l .`, `go vet ./...`, `go test -short ./...`, `golangci-lint run` |
| Routing and providers | `internal/llm/`, `internal/config/` | meta-model routing, capability tagging, LRU+TTL decision cache, benchmarks; providers from `providers.json` (`openai-compatible`, `openai-responses`, `anthropic`) | Go tests with `testify` and `sqlmock` |
| Router (planned for 2.0) | `router/` | Rust workspace, own image; `POST /v1/route` for the gateway callout; gets a snapshot from the Go service, asks nobody while it answers; the only scoring implementation | `scripts/router-check.sh` |
| Database | `internal/database/` | PostgreSQL (`lib/pq`); versioned goose migrations embedded in the binary (`internal/database/migrations/`), applied at start or by `pipimink migrate`, additive and backward compatible only | unit tests with `sqlmock`; `tests/` integration tests need a live PostgreSQL |
| Auth | `cmd/server/auth_middleware.go`, `oauth_handlers.go`, `token_handlers.go` | three tiers (Public, User, Admin): `X-API-Key`, Bearer tokens (`ppm_` prefix, stored hashed), OAuth2/OIDC sessions | Go tests |
| Console | `web/console/` | React 19, React Router, Vite, TypeScript, Tailwind 4 (theme in `src/app.css`), Vitest and Testing Library; embedded into the Go binary (`web/embed.go`) | `npx tsc --noEmit`, `npm test`, `npm run build` |
| Image and release | `Dockerfile`, `.github/workflows/release.yml` | multi-stage build; a `v*.*.*` tag pushes `ghcr.io/izzetee/pipimink` (`linux/amd64`, `linux/arm64`) and creates the GitHub Release from `CHANGELOG.md` | CI on every PR (`.github/BRANCH_PROTECTION.md`) |

## Where it runs

PiPiMink is self-hosted by its operators (Docker Compose files in the repository root, or the released image). Provider
keys and other values come from the environment, a git-ignored `.env` and `providers.json`, or the API key vault of a
running instance; this repository holds names and placeholders only (`.env.example`, `providers.example.json`). A merge
never releases or deploys anything; a release is the owner's `v*.*.*` tag. A merge that changes `df/sandbox/` publishes
the signed development image `pipimink-df-sandbox`, which is no PiPiMink release and reaches the Dark Factory only when
the owner pins its digest.

## OpenSpec and Design OS

- **OpenSpec is the change process**: one change per piece of work in `openspec/changes/<slug>/` (proposal, design,
  specs, tasks). Specs describe user-facing behaviour of the API, the console and the routing, framework-agnostic and
  checkable. Archived changes build `openspec/specs/`.
- **Design OS** lives in `product/` (`product-plan/` stays a git-ignored local export). It is the product and design
  source of the console: specs cite the Design OS section they refine (`product/sections/<id>/spec.md`), and a change
  that alters a section's behaviour or look updates its section file in the same change. The test
  `web/console/src/design-os.test.ts` keeps routes, sections and design tokens in step with the code.
- Console UI changes go Penpot first (`AGENTS.md`, skill `design-iteration`).

## Conventions

- Artifacts (code, specs, docs, commit messages) in English; the owner is addressed in German.
- Public repository: no private detail in any artifact (`AGENTS.md`, "Public repository").
- Smallest change that solves the task; prefer existing code, libraries and console components.
- Routing optimises output quality first, then the waiting time, not token cost. The router decides by the operator's
  own benchmark; among models equal within its margin speed, then cost, then capability tags decide, without an LLM
  call; the LLM-based selector stays for proxy mode without a router.
  There is one scoring implementation, in `router/core`.
- Every task in `tasks.md` names its check (a test, a command, a scenario).
- Every change states its impact on the database schema, the HTTP API (Swagger), environment variable names,
  `providers.json` fields and the Docker image, or "none", because operators need that to upgrade.
- Branches `feat/<slug>`, `fix/<slug>`, ... and Conventional Commits (`CONTRIBUTING.md`); a user-visible change adds a
  line under `[Unreleased]` in `CHANGELOG.md`.
- Pins: Go from `go.mod`, the npm lockfile, base images `tag@digest` when a change touches a `FROM` line, GitHub Actions
  a change adds or bumps by full commit SHA.

## Roadmap (Dark Factory)

Done (phase 2, archived under `openspec/changes/archive/`): `cleanup`, `container-hardening`, `ci-hardening`, `renovate`,
`config-readonly`, `versioned-migrations`, `graceful-shutdown`, `design-os-bootstrap`, `ui-a11y-tokens`,
`ui-a11y-shell`, `penpot-import` and the smaller follow-ups.

Open changes in `openspec/changes/`, in order. The Dark Factory (DF, `AGENTS.md` section "Dark Factory runs") builds
them; "Depends on" means merged, kind `done`, unless stated. A change starts only after the ones it depends on are
merged. The owner merges every PR that the Dark Factory builds, himself. A PR of the Pi team (rows 0 and 7) is merged by the
owner or, on his GO line, by his local Pi orchestrator (not the DF coordinator); a PR on a guardrail path is his alone.

| Order | Change | Size | Depends on | Executor | Merge |
| --- | --- | --- | --- | --- | --- |
| 0 | `df-readiness` (a), (b), (c): DF rules, sandbox image, check commands, OpenSpec revisions | M | none | Pi team, owner | (a) owner (guardrail); (b), (c) GO or owner |
| 1 | `user-token-expiry` (DF pilot): default and bounded lifetime for personal API tokens | S | 0 | DF | owner |
| 2 | `router-decision-api` M0: Rust spike, evaluation sets, scorer, go/no-go for the local model | M | 1, its Handoff H1; H5 inside it after the owner's gate | DF | owner, after his crate check (H2a) |
| 2c | `dev-seed`: example entries for a development instance, export and import of entries | M | 2b (M1); may run beside 2 | DF | owner |
| 2a | `router-decision-api` M1 to M4: router service, snapshot, decision records, image | L | 2, its Handoff H2b, 2c; its M2 also 2b (M3) | DF | owner |
| 2b | `benchmark-v2` M1 to M4: judges, runs, own categories, evidence for the router | L | 1; its M2 also 2c; M1 may run beside 2, later ones beside 2a (M1) | DF | owner |
| 3 | `gateway-catalog` M1, M2: model catalog from the gateway | L | 2a (M4) | DF | owner |
| 4 | `routing-profiles` M1 to M3: profiles, subjects, cost tiers, snippet generator | L | 3 | DF | owner |
| 5 | `console-2` M0: gateway health and source filter | M | 2a (M3) | DF | owner |
| 6 | `release-2-0` M1: routing mode setting | M | 4 | DF | owner |
| 7 | design sessions `brand-2`, then `console-2` together with `console-api-tokens` | M | 0 | Pi team with owner (Penpot) | owner merges the approval commits |
| 8 | `brand-2` build: brand assets | M | 7 (`brand-2` approval) | DF | owner |
| 9 | `console-2` M1 to M5: console redesign | L | 4, 6 (for M4), 7, 8 | DF | owner |
| 9a | `benchmark-v2` M5: benchmark screens | L | 2b, 7 (its frames), 9 (M4) | DF | owner |
| 10 | `console-api-tokens`: API tokens page | M | 1, 7, 9 (M1) | DF | owner |
| 11 | `release-2-0` M2, then the owner's tag | M | 2 to 10, Handoffs H3 and H7 of `router-decision-api`, owner step "version manifest" | DF, owner | owner |
| 12 | `gateway-auto-routing` M1, M2: benchmark export | M | 2a (M2), 2b (M3) | DF | owner |
| 13 | `router-core-rust`: one small Go seam fix; the rest moved to `router-decision-api` or was dropped | S | 11 | DF | owner |
| 14 | `category-similarity` (not written yet; only if b2 or c2 wins in order 2): own categories also found by similarity to the example prompts | M | 2a, 2b, the owner's answer on what may leave PiPiMink | DF | owner |

The router spike (order 2) comes right after `user-token-expiry`: its result decides the category detection that every
later routing step uses. `benchmark-v2` M4 and one benchmark run of the owner come before the router decides for real
traffic; its M1 comes first, then `dev-seed`, then the router's service. That M1 takes migration 2, then follow 2c (3), 2a (4), 3 (5) and 4 (6). Upgrades start with the router, then the Go
service. Before `release-2-0` M2 the owner does its step "version manifest": a root `package.json` is a guardrail
path, so its version and lockfile, if it exists by then, change in his own PR before task 7.1. Before the tag he
checks against a real gateway that decisions are not cached across virtual models. The changes are archived in the
order 2a, 3, 4, because the deltas of `gateway-catalog` and `routing-profiles` build on the ones before. Plan-only
changes stay open until their milestones are planned as changes of their own.

Backlog (not planned yet): `lib/pq` to `pgx`; `gorilla/mux` to the standard `net/http` router; settings and API keys
in the database (`config-in-db`); console read-only banner (needs a `design-iteration`); browser layout check (reflow
at 320 px, 200 % text); `eslint-plugin-jsx-a11y`; self-hosted console fonts; an isolated runner that tests generated
code for the benchmark (owner decision B6 of `benchmark-v2`, own security review); PostgreSQL service for integration
tests in CI; a short cache for the `/readyz` database ping; `ETag` for the benchmark export; a console page
for export and import of entries.
