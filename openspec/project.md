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
| Database | `internal/database/` | PostgreSQL (`lib/pq`); schema created and migrated at start, additive and backward compatible only | unit tests with `sqlmock`; `tests/` integration tests need a live PostgreSQL |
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
- **Design OS** is not in the repository yet (`product-plan/` is a git-ignored local export). When it is added, in a
  change of its own, it becomes the product and design source of the console: specs then cite the Design OS section they
  refine, and a change that alters a section's behaviour or look updates its Design OS files in the same change. Until
  then the console code and its theme are the reference.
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
