# Proposal: router-core-rust (plan only, reduced)

## Why

The first version of this plan moved the whole LLM core (selection, cache, provider adapters, tagging, judge) from Go to
Rust after 2.0, behind a seam, with parity proofs and a staged switch. The owner has since decided that only the routing
decision becomes Rust, as a small service from the start, and that Management stays Go. `router-decision-api` plans that
router. What is left here is one defect of the Go seam: `logMLXStatus` asserts the concrete type `*llm.Client` and
panics at start with any other implementation of `LLMInterface` once a local provider is configured.

## What Changes

- `logMLXStatus` in `cmd/server/server.go` asks through `LLMInterface` instead of asserting `*llm.Client`.
- Everything else of the first plan is dropped or moved; design "Milestones of the first plan" says so for each of M0 to
  M8.

## Capabilities

### New Capabilities

- `routing-core`: the Go LLM seam works with every implementation of its interface.

### Modified Capabilities

None.

## Impact

- This change: planning artifacts only. Later build: `cmd/server/server.go` and one new test.
- Database schema, HTTP API, environment variable names, `providers.json` fields, Docker image: none.

## Out of scope

- Provider adapters, tagging, judge, decision cache or chat forwarding in Rust; a switch between two cores; shadow mode.
- The Rust router itself (`router-decision-api`).
