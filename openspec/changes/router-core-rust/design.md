# Design: router-core-rust (plan only, reduced)

## Context

See proposal.md. `cmd/server` depends on `LLMInterface` (`cmd/server/interfaces.go`) for every LLM interaction. The
interface already has `IsLocalServerUsingMLX`, but `logMLXStatus` calls `s.llmClient.(*llm.Client)` for it. The router
of `router-decision-api` is a separate process and does not use this seam.

## Goals / Non-Goals

**Goals:** no panic at start with another `LLMInterface` implementation; a clear record of what became of the first
plan.

**Non-Goals:** any Rust code; a change of routing, tagging, judge or provider behaviour.

## Decisions

- **D1 Call the interface method** (decided). `logMLXStatus` calls `s.llmClient.IsLocalServerUsingMLX()`. No new
  interface: `benchmark.Judge` was only needed to move the judge, which stays in Go.
- **D2 The change keeps its directory** (decided), so links and history stay valid. It can be built at any time after
  `release-2-0` M2, and the release does not wait for it.

## Milestones of the first plan

| Milestone | Content | Now | Where, why |
| --- | --- | --- | --- |
| M0 | seam, judge interface, golden fixtures, re-validation | kept in part, moved in part, rest dropped | kept: the `*llm.Client` assertion (task 1.1). Moved: the check that an answered model is allowed, to the router (`router-decision-api` "Per-client candidate set") and to Management for proxy requests (`routing-profiles` D10). Dropped: `benchmark.Judge`, golden exchanges of LLM calls, prompt fingerprints |
| M1 | architecture spike: service, cgo or WASM | dropped, decided | the owner chose a separate service. Its spike is now about category detection (`router-decision-api` M0). The sandbox toolchain part (former task 2.0) is done in `df/sandbox/Dockerfile`; digest pin and the two hosts are its Handoff H1 |
| M2 | Rust workspace and CI | moved | `router-decision-api` task 2.1 and Handoff H2b |
| M3 | selection and cache parity | dropped | the router decides by its own rules without an LLM and has no decision cache; the LLM selector stays Go |
| M4 | provider adapters in Rust | dropped | the router calls no provider; the gateway or Go does |
| M5 | tagging and judge in Rust | dropped | both stay in Management (Go) |
| M6 | shadow mode | dropped | there is no second core to compare; the evaluation set of `router-decision-api` D18 measures quality instead |
| M7 | staged rollout | dropped | the gateway's virtual model and its fallback are the switch; `release-2-0` has `ROUTING_MODE` |
| M8 | retire the Go core | dropped | the Go selector serves proxy mode without a router |

## Risks / Trade-offs

- [A later wish to move more to Rust starts without a plan] → the first version stays in the Git history.

## Migration Plan

One small pull request; rollback is reverting it.

## Review round 1 of the first version (history)

The decision, task and section names in this table are those of the first version.

| Finding | Resolution |
| --- | --- |
| R4 rollout operations as checkboxes | fixed: M7 checkbox covers the repository work only; running stages and gates moved to Handoff |
| R7 `*llm.Client` assertion in `logMLXStatus` | fixed: D1, task 1.1, scenario "Alternative adapter at start" |
| S2 no trust boundary for a separate core | fixed: D7, D3 table row, requirement "Core trust boundary", task 2.1 |
| S3 fixtures recorded from real providers | fixed: `httptest` only, header allowlist, fixture checks (D4, task 1.2) |
| S13 no re-validation; unsalted prompt hash | fixed: D8, D5 (HMAC), requirement "Decisions re-validated by Go", shadow scenario |
| S17 private-setup wording | fixed: generic wording in Risks and Handoff |
