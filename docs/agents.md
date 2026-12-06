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

Only `ux-designer` has Penpot tools, through the official Penpot MCP server that runs on the owner's workstation while
he designs. The steps below are the owner's; the commands are never run by an agent. Only `ux-designer` reaches
`localhost:4400-4402`, and only through its granted tools.

### One-time setup (owner)

1. Node 22 and a Chromium-based browser, version 142 or later, with Local Network Access.
2. Add the server `penpot` to the user-level `~/.pi/agent/mcp-adapter.json` (never to the repository):
   `"url": "http://localhost:4401/mcp"`, a `"description"` and `"excludeTools": ["import_image"]`, nothing else. The
   entry makes `penpot` visible in every Pi session of every project (through the `mcp` proxy) while the server runs.
   Main sessions never call a Penpot tool.
3. In your Penpot instance create the file `PiPiMink UI` with the pages `main` and `library`.
4. Start the server (see each session), then Pi (or `/reload`), so the tools are cached; `/mcp` lists `penpot`.
5. Once, before the first design session, run this smoke in your own terminal:

   ```sh
   b='{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"smoke","version":"0"}}}'
   for h in 'X-Smoke: control' 'Origin: https://smoke.invalid' 'Host: smoke.invalid:4401'; do curl -s -m 5 -o /dev/null -w '%{http_code}\n' -X POST -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' -H "$h" --data "$b" http://localhost:4401/mcp; done
   ```

   It prints `200`, then a 4xx code twice. Otherwise tell the orchestrator, which records the ledger line
   `penpot-origin-smoke: accepted risk as worded in docs/agents.md, Accepted risk on 4401 and 4402 (owner <UTC>)`.

### Each design session (owner)

1. In Penpot, save a named version of `PiPiMink UI` (version history) before connecting. It is the restore point
   for any unwanted change.
2. Start `env -i HOME="$HOME" PATH="$PATH" npx -y @penpot/mcp@2.19.1`. Only `HOME` and `PATH` reach it, so no
   `PENPOT_MCP_*` variable and no token from the environment is passed on, and it stays on `localhost`. If it fails, fix
   `PATH` and retry the same start; otherwise stop. There is no other start.
3. Bind check, counts only, before connecting:

   ```sh
   lsof -nP -iTCP:4400-4402 -sTCP:LISTEN | awk 'NR>1 {print $9}' | grep -vcE '^(127\.0\.0\.1|\[::1\]):440[0-2]$'
   lsof -nP -iTCP:4400-4402 -sTCP:LISTEN | awk 'NR>1' | wc -l
   ```

   The first prints `0`, the second at least `3`. Otherwise stop the server and do not connect.
4. Open `PiPiMink UI`. In Plugins, load `http://localhost:4400/manifest.json` and allow the Local Network Access
   prompt for the Penpot origin only. Open the plugin and use "Connect to MCP server". Connect only this file. The
   permission persists for the Penpot origin; reset it in the browser's site settings if wanted.
5. Keep the tab active and the plugin open. No other browser window is open and you do not browse: only the Penpot tab,
   in this Chromium. Quit every other browser (Safari, Firefox, any without Local Network Access).
6. Stop the server as soon as the `ux-designer` run ends, before any review starts; the next run starts again at step 1.

### Library assets

A `ux-designer` run may create and maintain Penpot library colours, typographies and components only when the
orchestrator's prompt carries a `library:` line from an approved OpenSpec change; it marks them with the change's slug
(shared plugin data `pipimink`/`created-by`). Each run logs asset counts and a fingerprint of all other assets and of the
shapes of `main` and `library`, and `design-iteration` stops on a mismatch; the designer computes these lines itself, so
they catch slips, not intent. The named version before each run and your look before `design: approved` are the main
control.

### Accepted risk on 4401 and 4402

`excludeTools` hides `import_image` from Pi only; the server still offers it on 4401.
A caller of 4401, while the plugin is connected or posing as it on 4402, could write PNG bytes to any path through
`export_shape` and read any file the owner can read through `import_image`.
Local Network Access covers browser requests to loopback from Chromium 142; its coverage of WebSocket connections (4402)
is unverified (chromestatus lists it for 147).
Local processes outside the browser are not covered by it: only the rule that no agent but `ux-designer` contacts
`localhost:4400-4402`, and the server running only during a `ux-designer` run, limit them. The owner accepts this risk
for this repository by merging the change that adds this section (a guardrail change, owner merge only).

### Version pin

The start names one exact version, never a dist-tag: `2.19.1` for Penpot 2.19.x. Its public `dist.integrity` is
`sha512-pLgLfUjgaiR/NXAMe8TMYztyVHaZW7ysFhAAr26PZVXtFrsGOoSY5rm3hM3y0JCD1HHhNEXzQMio9oCNB/ej6Q==`; compare it with
`npm view @penpot/mcp@2.19.1 dist.integrity`. When the Penpot instance moves to another release line, a small
owner-merged PR moves the pin and this value. Only the top package and its integrity are pinned, not its dependencies,
and the server can still read credential files such as `~/.npmrc` with the owner's rights; running it in a container
without a home mount (a separate follow-up change) covers both.
