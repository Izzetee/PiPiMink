# Project: PiPiMink

PiPiMink is an open-source Go HTTP service that routes each prompt to the LLM most likely to give the best output for it.
A meta-model reasons over capability tags that every model wrote about itself and picks the model; the prompt is then
forwarded to it. It speaks OpenAI-compatible APIs, the OpenAI Responses API and Anthropic natively, and offers
OpenAI- and Ollama-compatible endpoints plus a React admin console. The user-facing description is `README.md` and
`SETUP.md`; the project context for agents is `AGENTS.md`.

## Stack

| Part | Path | Technology | Checks |
| --- | --- | --- | --- |
| Service | `main.go`, `cmd/server/`, `internal/` | Go (`go` line of `go.mod`), `gorilla/mux` handlers, interface-driven dependencies (`cmd/server/interfaces.go`), Swagger in `docs/` | `gofmt -l .`, `go vet ./...`, `go test -short ./...`, `golangci-lint run` |
| Routing and providers | `internal/llm/`, `internal/config/` | meta-model routing, capability tagging, LRU+TTL decision cache, benchmarks; providers from `providers.json` (`openai-compatible`, `openai-responses`, `anthropic`) | Go tests with `testify` and `sqlmock` |
| Database | `internal/database/` | PostgreSQL (`lib/pq`); versioned goose migrations embedded in the binary (`internal/database/migrations/`), applied at start or by `pipimink migrate`, additive and backward compatible only | unit tests with `sqlmock`; `tests/` integration tests need a live PostgreSQL |
| Auth | `cmd/server/auth_middleware.go`, `oauth_handlers.go`, `token_handlers.go` | three tiers (Public, User, Admin): `X-API-Key`, Bearer tokens (`ppm_` prefix, stored hashed), OAuth2/OIDC sessions | Go tests |
| Console | `web/console/` | React 19, React Router, Vite, TypeScript, Tailwind 4 (theme in `src/app.css`), Vitest and Testing Library; embedded into the Go binary (`web/embed.go`) | `npx tsc --noEmit`, `npm test`, `npm run build` |
| Image and release | `Dockerfile`, `.github/workflows/release.yml` | multi-stage build; a `v*.*.*` tag pushes `ghcr.io/izzetee/pipimink` (`linux/amd64`, `linux/arm64`) and creates the GitHub Release from `CHANGELOG.md` | CI on every PR (`.github/BRANCH_PROTECTION.md`) |

## Where it runs

PiPiMink is self-hosted by its operators (Docker Compose files in the repository root, or the released image). Provider
keys and other values come from the environment, a git-ignored `.env` and `providers.json`, or the API key vault of a
running instance; this repository holds names and placeholders only (`.env.example`, `providers.example.json`). A merge
never releases or deploys anything; a release is the owner's `v*.*.*` tag.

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
- Routing stays LLM-based over capability tags and optimises output quality, not token cost.
- Every task in `tasks.md` names its check (a test, a command, a scenario).
- Every change states its impact on the database schema, the HTTP API (Swagger), environment variable names,
  `providers.json` fields and the Docker image, or "none", because operators need that to upgrade.
- Branches `feat/<slug>`, `fix/<slug>`, ... and Conventional Commits (`CONTRIBUTING.md`); a user-visible change adds a
  line under `[Unreleased]` in `CHANGELOG.md`.
- Pins: Go from `go.mod`, the npm lockfile, base images `tag@digest` when a change touches a `FROM` line, GitHub Actions
  a change adds or bumps by full commit SHA.

## Roadmap (phase 2)

Open changes in `openspec/changes/`, in order. A change starts only after the ones it depends on are merged.

| Order | Change | Size | Depends on | Merge |
| --- | --- | --- | --- | --- |
| 1 | `cleanup`: module path, tidy `go.mod`, fail-closed admin script, stale files | S | none | GO or owner |
| 2 | `container-hardening`: pinned non-root image without baked config, write-back under any UID, `/healthz`, `/readyz` | S | 1 | GO or owner |
| 3 | `ci-hardening`: one `ci-ok` gate, console ESLint, image scan, pinned actions, signed releases | M | 2 | owner (guardrail) |
| 4 | `renovate`: Renovate replaces Dependabot with classes A/B/C | S | 3 (`ci-ok` gates automerge, tool pins to track) | owner (guardrail) |
| 5 | `config-readonly`: read-only config mode, providers file path, validated key names | S | 1, 2 (shared write helper) | GO or owner |
| 6 | `versioned-migrations`: goose migrations, transactional baseline, `pipimink migrate` | M | 1, 2, 5 (`server.go`, `SETUP.md` section) | GO or owner |
| 7 | `graceful-shutdown`: drain on `SIGTERM`, `SHUTDOWN_TIMEOUT`, header-read timeout | S | 6 (`main.go`, start-up path) | GO or owner |
| 8 | `design-os-bootstrap`: Design OS product files for the console plus a drift test | M | none (after 3 for lint) | owner (guardrail) |
| 9 | `ui-a11y-tokens`: console colour contrast, field borders and switch tracks, named switches, visible focus, working theme toggle | L | 8 | GO or owner |
| 10 | `ui-a11y-shell`: shell keyboard and landmarks, status messages, focus not obscured, reduced motion | M | 9 | GO or owner |
| 11 | `penpot-import`: Penpot library (colours, typographies, components) and the current console screens from the Design OS files, with a token drift count | M | 9, 10, `penpot-library-rule` | GO or owner |
| 12 | `router-core-rust` (plan only): Rust routing core behind `LLMInterface`, architecture open | L | 1-7 | per milestone |
| 13 | `gateway-auto-routing` (plan only): versioned benchmark export for an external AI gateway | L | 1-7 | per milestone |

Change 4 can run in parallel with 5 to 7 (no shared files); 5, 6 and 7 share `cmd/server/` start-up code and run in
order. Plan-only changes stay open until their milestones are planned as changes of their own.

Backlog (not planned yet): `lib/pq` to `pgx`; `gorilla/mux` to the standard `net/http` router; settings and API keys in
the database (`config-in-db`); console read-only banner (needs a `design-iteration`); browser layout check (reflow at 320 px, 200 % text); `eslint-plugin-jsx-a11y`;
self-hosted console fonts; a lock for scheduled benchmarks across replicas; PostgreSQL service for integration tests in
CI; a short cache for the `/readyz` database ping; `ETag` for the benchmark export; a default
expiry for personal API tokens (`user-token-expiry`, needs a console design).
