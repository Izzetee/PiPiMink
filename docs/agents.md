# Agents

This repository has its own agent team for Pi. The rules are in [`AGENTS.md`](../AGENTS.md),
including the [public repository rules](../AGENTS.md#public-repository). The team is the maintainer's tool; outside
contributors follow [`CONTRIBUTING.md`](../CONTRIBUTING.md) and need none of this.

| Path | Content |
| --- | --- |
| `.pi/agents/` | `planner`, `implementer`, `reviewer`, `security`, `verifier`, `scribe`, `arbiter`, `ux-designer`, `a11y-reviewer` (model and effort in the frontmatter, GitHub Copilot profile) |
| `.pi/skills/run-iteration/` | One change end to end; modes `lead` and `batch` |
| `.pi/skills/design-iteration/` | One console UI design task in Penpot before code |
| `.pi/skills/openspec-*`, `.pi/prompts/opsx-*` | OpenSpec workflow skills and commands (`openspec init --tools pi`; generated, so `.markdownlint-cli2.jsonc` skips them) |
| MCP servers | `wiki` and `penpot` come only from the user-level Pi config (`~/.pi/agent/mcp-adapter.json`), so subagents such as `scribe` and `ux-designer` can use them; this repository holds no MCP server file, URL or token |

## Start

1. Open the clone in Zed and start Pi in the agent panel (or `pi` in a terminal at the repository root); grant project
   trust so Pi reads `.pi/`. Trust only a clone whose `origin` is `Izzetee/pipimink` and whose `.pi/` you have read: the
   agent files decide which tools the team gets.
2. Choose the GitHub Copilot models (profile `copilot`); the agent files name `github-copilot/*` models.
3. Optional: if your user-level Pi config defines the private wiki MCP server named `wiki`, start Pi or Zed with the
   token that entry reads in the environment. The token and the server's address stay in your user-level setup and are
   never committed. `/mcp` shows whether `wiki` is connected; without it the team works and only the wiki changelog is
   skipped.
4. Set the commit identity of the clone to your GitHub noreply address (`git config user.email`); the team stops on any
   other address.
5. Run a change: `/skill:run-iteration <slug> <goal>`; several ready changes with one GO: `/skill:run-iteration lead`;
   dependency updates: `/skill:run-iteration batch`; console UI design first: `/skill:design-iteration <slug>`.

The team plans, builds, reviews and opens the PR; the owner approves the plan and merges (or gives a GO line). It never
tags, releases or deploys: after a merge it tells the owner whether the change belongs in the next release.

## Penpot

Only `ux-designer` has Penpot tools, through the maintainer's hosted Penpot MCP endpoint. The steps below are the
owner's; the commands are never run by an agent. No Penpot MCP server runs on the workstation.

### One-time setup (owner)

1. A Chromium-based browser and your Penpot instance, with the file `PiPiMink UI` and the pages `main` and `library`.
2. Add the server `penpot` to the user-level `~/.pi/agent/mcp-adapter.json` (never to the repository): the `"url"` of
   the maintainer's hosted Penpot MCP endpoint, the header `"Authorization": "Bearer ${PENPOT_MCP_KEY}"`, a
   `"description"` and `"excludeTools": ["import_image"]`, nothing else. The entry makes `penpot` visible in every Pi
   session of every project (through the `mcp` proxy). Main sessions never call a Penpot tool.
3. Start Pi with a launcher that injects `PENPOT_MCP_KEY` from the maintainer's secret store into the session
   environment. The key rotates every 90 days, handled by the maintainer; it is never written to the repository, a
   prompt or a log. `/mcp` lists `penpot`.

### Each design run (owner)

1. In Penpot, save a named version of `PiPiMink UI` (version history). It is the restore point for any unwanted change.
2. Open `PiPiMink UI` in one browser tab and use "Connect here" in the toolbar. Connect only this file; keep the tab
   active.

### Library assets

A `ux-designer` run may create and maintain Penpot library colours, typographies and components only when the
orchestrator's prompt carries a `library:` line from an approved OpenSpec change; it marks them with the change's slug
(shared plugin data `pipimink`/`created-by`). Each run logs asset counts and a fingerprint of all other assets and of the
shapes of `main` and `library`, and `design-iteration` stops on a mismatch; the designer computes these lines itself, so
they catch slips, not intent. The named version before each run and your look before `design: approved` are the main
control.
