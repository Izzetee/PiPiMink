# Tasks: design-os-bootstrap

## 1. Drift test first

- [x] 1.1 Write `web/console/src/design-os.test.ts` (design D5) covering every scenario of `specs/design-os/spec.md`;
  check: it fails on the empty `product/` with messages naming the missing files

## 2. Product files

- [x] 2.1 `product/product-overview.md`, `product/product-roadmap.md`, `product/data-model/data-model.md` from the code
  and `README.md` (D3); check: the "Core files present" part of the test passes and markdownlint passes
- [x] 2.2 `product/design-system/colors.json` and `typography.json`; check: the token scenarios pass
- [x] 2.3 `product/shell/spec.md` (shell, navigation, user menu, theme toggle); check: markdownlint passes
- [x] 2.4 `product/sections/<id>/spec.md` for the seven sections of design D2, each with the six required headings,
  states including empty, loading and error, and under `## API` the console type file it uses (none for `setup`,
  design D4); check: the section scenarios and "Named type files exist" pass, and
  `find product -name '*.ts' | wc -l` prints `0`

## 3. Rules and docs

- [x] 3.1 Update the "Design OS, OpenSpec and Penpot" paragraph of `AGENTS.md` and the "OpenSpec and Design OS" section
  of `openspec/project.md` (Design OS lives in `product/`; console changes cite and update their section; export
  `product-plan/` stays ignored); check: `grep -c 'not in this repository yet' AGENTS.md` and
  `grep -c 'not in the repository yet' openspec/project.md` print `0`, markdownlint passes
- [x] 3.2 `CHANGELOG.md` line; check: markdownlint passes

## 4. Final checks

- [x] 4.1 `cd web/console && npm ci && npx tsc --noEmit && npm test`; public text check prints `0` (the product files
  describe only the public console); `openspec validate design-os-bootstrap --strict` passes

## Handoff

- Owner merges this guardrail PR himself (never on a GO line).
- Optional, before "Start": the owner places his local Design OS export in `.plans/design-os-bootstrap/` (git-ignored)
  if he wants it reconciled (design D3).
- Next change `penpot-enable` needs the owner's Penpot session (`docs/agents.md`).
