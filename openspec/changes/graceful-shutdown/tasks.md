# Tasks: graceful-shutdown

## 1. Shutdown

- [x] 1.1 Refactor start-up into `Run(ctx)` with `http.Server{ReadHeaderTimeout: 10s}`, signal handling in `main.go`,
  `SHUTDOWN_TIMEOUT`, scheduler stop, database close, telemetry flush (D1); check: tests in `cmd/server` for the
  scenarios "In-flight request completes", "New connections refused while draining", "Timeout reached" and
  "Slow client"

## 2. Docs and final checks

- [x] 2.1 `.env.example` (`SHUTDOWN_TIMEOUT` with a comment), a `README.md` pointer to the `SETUP.md` configuration reference for `SHUTDOWN_TIMEOUT` (the README has no variable table), `SETUP.md`
  (termination grace period above `SHUTDOWN_TIMEOUT`, the platform's pre-stop delay of D2), `CHANGELOG.md`; check:
  markdownlint passes and `grep -c 'SHUTDOWN_TIMEOUT' .env.example` prints `1`
- [x] 2.2 `cd web/console && npm ci && npm run build`, `gofmt -l .` (empty), `go vet ./...`, `go test -short ./...`,
  `golangci-lint run` when installed; secret grep and public text check print `0`;
  `openspec validate graceful-shutdown --strict` passes

## Handoff

- None. No owner action beyond the plan gate and the merge.
