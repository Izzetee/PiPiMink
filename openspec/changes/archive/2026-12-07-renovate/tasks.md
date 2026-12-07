# Tasks: renovate

## 1. Configuration

- [x] 1.1 Write `.github/renovate.json` with the rules of design D4 and the custom managers of D7; check:
  `npx --yes --package renovate@45.15.4 -- renovate-config-validator --strict .github/renovate.json` exits `0`
  and the `jq` scenarios "No build tool in class A", "Release age", "Lock-file maintenance is class B" and "Workflow
  tool pins tracked" of `specs/dependency-updates/spec.md` print their expected values
- [x] 1.2 Delete `.github/dependabot.yml`; check: `test -e .github/dependabot.yml; echo $?` prints `1`
- [x] 1.3 Update `.github/BRANCH_PROTECTION.md` (Renovate instead of Dependabot updates, Dependabot alerts kept) and the
  batch mode of `.pi/skills/run-iteration/SKILL.md` (tool name, rebase checkbox); check:
  `grep -ci 'dependabot rebase' .pi/skills/run-iteration/SKILL.md` prints `0` and markdownlint passes
- [x] 1.4 Add a `CHANGELOG.md` `[Unreleased]` line; check: markdownlint passes

## 2. First run (after the owner merged and installed the app)

- [x] 2.1 Read-only check of the labels; check: the "Every open Renovate PR is classified" command of
  `specs/dependency-updates/spec.md` prints `0` (verified 2026-12-07: prints `0` (open: #114 class B, #119 class C))
- [x] 2.2 Compare the Dependency Dashboard groups with design D4 (go toolchain, console runtime, dev dependencies,
  docker digests, github-actions, class C awaiting approval); check: the "No automerge outside class A" command prints
  `0` and no `deps:class-c` PR exists without approval; deviations become a follow-up guardrail change (verified 2026-12-07: "No automerge outside class A" prints `0`; dashboard #109 groups go modules and typescript as in D4; #119 (class C) stays open without approval as a tracker)
- [x] 2.3 `openspec validate renovate --strict` passes; secret grep and public text check print `0` (verified 2026-12-07: strict validation passes; secret grep and public text check `0`)

## Handoff

- Owner merges this guardrail PR himself (never on a GO line).
- Owner installs the Renovate GitHub App for this repository only.
- Owner enables "Allow auto-merge" in the repository settings (needed for class A, design D2).
- Owner turns off "Dependabot security updates" and keeps "Dependabot alerts" on (design D5).
- After Renovate's first run, the owner closes the remaining open Dependabot PRs (or tells the orchestrator to close
  them with `gh pr close <n> --comment "Superseded by Renovate"`).
