# Tasks: router-core-rust (reduced)

The first version had milestones M0 to M8; design "Milestones of the first plan" says what became of each.

## Dark Factory execution

The build task runs in the Dark Factory (DF) project `PPM` with the personas of `docs/df/personas.md` and the rules of
the `AGENTS.md` section "Dark Factory runs".

- Units: one coordinator task, one `implementer` iteration, one `reviewer` task, one pull request into `main`; the owner
  merges it. No `security` task: no authentication, token or logging of request data is touched.
- Order: `depends_on` `release-2-0` M2 (kind `done`).
- Completion per role as in the `AGENTS.md` section.

## 1. Seam fix (Go)

- [ ] 1.1 Test first: start-up with a stub `LLMInterface` and a local provider, then replace the `*llm.Client` assertion
  in `logMLXStatus` (D1); check: scenario "Other implementation at start" passes, `go test -short ./...` passes, and
  `grep -rn '\.(\*llm\.Client)' --include='*.go' cmd | wc -l` prints `0`
- [ ] 1.2 Final checks: `scripts/df-check.sh` and `scripts/safety-check.sh --only text --text <PR text file>`; check:
  `0 fail` and only `ok` lines
- [ ] 1.3 Adds its example entries (`dev-seed` D9): none expected; check: "Every stored kind"
  (`internal/entries/kinds_test.go`) passes

## Handoff

- None. The owner items of the first version (sandbox toolchain, Cargo hosts, Rust CI jobs) are in the Handoff of
  `router-decision-api`.
