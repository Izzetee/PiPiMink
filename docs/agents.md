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

Only `ux-designer` has Penpot tools, through the maintainer's hosted Penpot MCP endpoint. The one exception is the
read-only export of `AGENTS.md`: the orchestrator may call `export_shape` alone, through the tool `penpot_export` of a
design session that holds the key, else through the maintainer's local export script in a separate session; never another
Penpot tool, never from a shell, and `ux-designer` and the reviewers never get the tool. The owner's steps
below (setup, named version, "Connect here", disconnect, restore) are the owner's own and no agent runs their commands.
No Penpot MCP server runs on the workstation.

### One-time setup (owner)

1. A Chromium-based browser and your Penpot instance, with the file `PiPiMink UI` and the pages `main` and `library`.
2. Add the server `penpot` to the user-level `~/.pi/agent/mcp-adapter.json` (never to the repository): the `"url"` of
   the maintainer's hosted Penpot MCP endpoint, the header `"Authorization": "Bearer ${PENPOT_MCP_KEY}"`, a
   `"description"` and `"excludeTools": ["import_image"]`, nothing else. The entry makes `penpot` visible in every Pi
   session of every project (through the `mcp` proxy). Main sessions call no Penpot tool, except the orchestrator's
   `penpot_export` below.
3. Start Pi with a launcher that injects `PENPOT_MCP_KEY` from the maintainer's secret store into the session
   environment. The key rotates every 90 days, handled by the maintainer; it is never written to the repository, a
   prompt or a log. `/mcp` lists `penpot`. **Known limit**: the key sits in the environment of the whole launcher
   session, so every agent shell of that session inherits it; only rules keep it out of output. Start the launcher only
   for design sessions and do other work in a session without it. A design session may also start from the editor's
   agent panel through a separate agent profile in the editor that runs the launcher; the normal profile stays keyless.
   The launcher starts a design session only inside the maintainer's local network and refuses otherwise, so the key
   does not leave it. It may also provide the tool `penpot_export` (a local extension that runs outside the bash
   sandbox, calls `export_shape` alone and refuses paths outside the session's working directory). It may also provide a
   second tool, `penpot_postrun_checks` (a maintainer-provided tool, only for the orchestrator): after each `ux-designer`
   run it performs the post-run checks 1 (git config and hooks) and 5 (user-level files) of `design-iteration` outside
   the bash sandbox with the skill's exact commands and answers `check1=<n>`, `check5=<n>` and, when check 5 is not `0`,
   up to 5 `check5-where: <count> <folder>` lines. The orchestrator calls it before any git command; a check passes only
   when it is exactly `0`. Otherwise it stops, shows you the where-lines, you decide and the ledger records the decision.
   Without the tool the skill runs both checks in the sandboxed shell as before.
4. Pause the auto-updaters of skills and agents (anything that rewrites files under `~/.pi/agent` or `~/.agents`) for
   the duration of a design change: check 5 counts every file there that is newer than the launch, so an update that
   lands during a run fails the check.
5. `excludeTools` only hides tools from Pi. The hosted server runs in remote (multi-user) mode without file system
   access and offers no `import_image`; the maintainer pins its version together with Penpot. Do not rely on the
   exclusion alone if that ever changes.

### Each design run (owner)

1. In Penpot, save a named version of `PiPiMink UI` (version history). It is the restore point for any unwanted change.
2. Open `PiPiMink UI` in one browser tab and use "Connect here" in the toolbar. Connect only this file; keep the tab
   active: browser memory or energy savers freeze background tabs and break the plugin connection, so add the Penpot
   site to the "always keep active" list or turn the saver off during a run.
3. When the `ux-designer` run ends and the orchestrator's checks pass, the design session prints exactly one line
   `EXPORT <absolute frames dir> <board-id> ...` (ids are the `id:` values of the designer's `board: <name> id: <id>`
   log lines and match `^[A-Za-z0-9_-]+$`; names are never used). Its shell is sandboxed and never
   reaches Penpot, and a codemode script cannot export (the adapter returns only text, so the image is lost). If the tool
   `penpot_export` is available, the orchestrator still prints the line (for the ledger), calls the tool with the same arguments (`frames_dir`, `board_ids`) and treats
   its answer exactly like the separate session's answer below. Otherwise hand the
   line to the orchestrator of a separate, unsandboxed session of yours (an agent action, the read-only export
   exception above): it runs the maintainer's local export script,
   which calls only `export_shape` over the MCP HTTP endpoint with the key from the launcher environment, retries on
   timeouts or a missing image, writes `<board-id>.png` (mode 0600) and answers `exported n/n`. Any other answer means
   stop. The design session then checks the PNGs; a missing board is re-exported for that id only (with the tool when
   available). Then disconnect the
   plugin (or close the tab) and tell the orchestrator. Reviews and other agents run only after that, so nobody with
   the key can write to the file meanwhile. The next run starts again at step 1.
4. Restoring a named version may not reset the page `wip/<slug>`: after a restore the designer checks that page and the
   ledger records leftovers.

### Library assets

A `ux-designer` run may create and maintain Penpot library colours, typographies and components only when the
orchestrator's prompt carries a `library:` line from an approved OpenSpec change; it marks them with the change's slug
(shared plugin data `pipimink`/`created-by`). Each run logs asset counts and a fingerprint of all other assets and of the
shapes of `main` and `library`, and `design-iteration` stops on a mismatch; the designer computes these lines itself, so
they catch slips, not intent. The named version before each run and your look before `design: approved` are the main
control.
