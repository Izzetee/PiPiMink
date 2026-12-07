# Design: penpot-sync-a11y

## Context

See `proposal.md` for the why. Current state:

- Penpot after `penpot-import` (approved 2026-12-06): the local library of `PiPiMink UI` holds 64 colours, 40
  typographies, 35 components and 80 `Icon/…` components on the page `library`, and twelve frames `shell/…` and
  `screen/…` on `main`. They mirror the console after #133 (`ui-a11y-sections`). Since then only #139
  (`ui-a11y-controls`) changed the console: native selects, tabs with the tabs pattern, sortable headers, pressed
  buttons with a check icon, labels with the required marker, field errors, the admin access state, 320 px fixes and the
  LDAP card at full opacity.
- Tokens and icons are unchanged since #135:
  `git diff --name-only 1ab3bc8 HEAD -- product/design-system/colors.json product/design-system/typography.json web/console/src/app.css | wc -l`
  prints `0`; the two `jq` commands of `penpot.md` print `64` and `40`; its icon command prints `80`, and `Check`, `X`,
  `ChevronDown`, `Key`, `KeyRound`, `Pencil`, `Trash2`, `Clock` already exist as `Icon/…`.
- The library grant and asset check of `.pi/agents/ux-designer.md` (`penpot-library-rule`, #130) and the hosted Penpot
  MCP flow of `docs/agents.md`, `## Penpot` (#137) are merged: the owner saves a named version, opens `PiPiMink UI` in
  one tab and uses "Connect here"; after the run the orchestrator exports every board of `wip/<slug>` with
  `export_shape` alone; then the owner disconnects, before any review.
- Only `ux-designer` writes in Penpot. It marks every asset it creates with the slug and may change only marked assets;
  the `penpot-import` components and the pages `main` and `library` stay untouched. Replacing and deleting there is the
  owner's.
- The design plan (`.plans/penpot-sync-a11y/design/plan.md`, private) was shown to the owner: "Start", Q1 = b (dialog
  frame with the disabled submit plus the frame with the error banner), Q2 = a (the owner deletes the three replaced
  components after approval). The brief named `components/setup`; setup and login live in `pages/SetupPage.tsx` and
  `pages/LoginPage.tsx`.

## Goals / Non-Goals

**Goals:** a library and 18 frames that match console v0.8.1, built only from library assets and checkable by the count
lines of `penpot.md`; a component and frame list in `penpot.md` that later design sessions start from.

**Non-Goals:** redesigns (the code wins on conflict, a difference is a defect), new tokens or icons, pixel-identical
frames, Penpot native tokens, any automation that contacts Penpot outside `ux-designer` and the orchestrator's export.

## Decisions

### D1 Library grant

One grant line covers runs 1 to 3 and their fix rounds: run 1 creates the 19 components of D3, runs 2 and 3 create no
library asset, so the marked totals stay `0/0/19`. Runs 2 and 3 keep the grant so a fix round can correct a marked
component a later review finds. Run 4 is read-only and gets no grant, so the agent rule forbids every library write in
it; its `assets: connect` and `assets: end` lines must be equal apart from `connect`/`end` (`marked=0/0/19` on both).
The orchestrator copies this line byte-identical into the prompts P1 to P3 and their fix rounds (P5), never into P4, as
a line of its own outside the brief, only after the owner's "Start" in the current session (G0):

library: penpot-sync-a11y colors=0 typographies=0 components=19

No `change=` part: no colour or typography of another slug changes. The count is that of the design plan (19); it did
not change.

### D2 Pages and boards

Everything is built on `wip/penpot-sync-a11y`: the 19 main components on one board `library/components-a11y`, and the
18 frames of D5 as top-level boards built new from library instances. No board of `main` is copied: the plugin
creates a copy next to its original on `main` first, which changes the page counts and the fingerprint of the agent
rule and stops the run. Rebuilt frames
keep their names; the owner deletes the old ones on `main` before he moves the new ones (G4).

### D3 Components, light theme only

New components may nest instances of the 35 `penpot-import` components and of `Icon/…`, never change them. Dark frames
override fills and texts to `dark/…` colours (keeps the links). Focus variants draw the console's solid 2 px
`focusRing` outline, outside with a 2 px offset, or inside where the code uses `-outline-offset-2`. A console class
without a role maps to the nearest role and is listed under `unmapped:`; a text colour without a role maps to the
nearest text role whose pair already has a row in `contrast.md`, the lighter one when two are equally near (so no pair
besides those of D6 needs a new row). Line numbers below are those of v0.8.1 (`6b68692`), paths relative to
`web/console/src/`.

| Component | State drawn | Mirrors |
| --- | --- | --- |
| `Tab/Selected` | icon, label `activeText` `sans/sm/medium`, 2 px underline `action` (indigo-600) | `components/settings/Settings.tsx:84-94`, `components/auth/AuthAndUsers.tsx:66-76` |
| `Tab/Unselected` | icon, label `textMuted`, no underline | same |
| `Tab/Focus` | selected plus the 2 px ring inside (`-outline-offset-2`) | the Settings and Users tabs only (`Settings.tsx:84-94`, `AuthAndUsers.tsx:66-76`, `hooks/useTabs.ts`); the Config tabs draw the ring outside (`components/config-and-benchmarks/ConfigBenchmarks.tsx:17-26`) |
| `SortHeader/Ascending` | label uppercase `textMuted` `sans/xs/semibold`, letter spacing 0 (`tracking-wider` `unmapped:`), `Icon/ChevronDown` 12 px rotated 180° | `components/model-dashboard/ModelDashboard.tsx:197-219` |
| `SortHeader/Descending` | same, chevron not rotated | same |
| `SortHeader/Unsorted` | label only | same |
| `SortHeader/Focus` | ascending plus the ring around the button | same |
| `Filter/Pressed` | `Icon/Check` 12 px and label `sans/xs/medium`, `activeSurface` (code `indigo-100`, `unmapped:`) and `activeText` | `ModelDashboard.tsx:257-277` |
| `Select/Default` | value `text`, border `fieldBorder`, fill `surface`, `Icon/ChevronDown` 16 px as the browser's arrow (`unmapped:`) | `components/settings/SettingField.tsx:92-113` |
| `Select/Focus` | default plus the ring; border unchanged | `SettingField.tsx:92-113` only (no `focus:border` class there; the dialog's fields turn their border `indigo-300` on focus, D5) |
| `Select/Disabled` | fill `field`, border `fieldBorder`, value `text`, no opacity; the browser's own dimming of a disabled select is not drawn (`unmapped:`, noted in `handoff.md` and the `penpot.md` row, checked in the built app: Review) | `SettingField.tsx:101` |
| `Field/Required` | label `textSecondary` with asterisk `error.text`, nested `Input/Default` | `components/provider-management/ProviderModal.tsx:86-101` |
| `Field/Legend` | "* Required": asterisk `error.text`, text `textSecondary`, `sans/xs/normal` | `ProviderModal.tsx:82-84` |
| `Field/Error` | label `textMuted`, nested `Input/Default` with fill `field` and mono value, error line `error.text` `sans/xs/normal` below; border unchanged | `pages/SetupPage.tsx:263-284` |
| `Dialog/Header` | title `text` `sans/sm/semibold`, close 24 × 24 with `Icon/X` 16 px `textMuted`, bottom border `borderSubtle`, 448 px wide | `ProviderModal.tsx:66-78`, `components/settings/ApiKeyVault.tsx:277-288` |
| `AdminRequired/Key` | panel `warning.surface` (code `amber-50/60`, drawn full), `Icon/Key` `warning.text`, heading and label `warning.text` (code `amber-800`, `unmapped:`), sentence, password field (border `fieldBorder`, fill `surface`), nested `Button/Warning` "Use key" | `components/shell/AdminRequired.tsx:22-63` |
| `AdminRequired/Rejected` | Key plus the line "Key rejected (401)" `error.text` `sans/xs/medium` | `AdminRequired.tsx:32-34` |
| `KeyCard/Default` | stored key card: tile `warning.surface` with `Icon/KeyRound`, variable name, masked value, "Updated …"; buttons hidden | `ApiKeyVault.tsx:114-171` |
| `KeyCard/Focus` | the same with "Update" (ring) and "Delete" shown, 24 × 24 each | `ApiKeyVault.tsx:132-155` |

Replaced by the owner after approval (G4, Q2 = a), never by an agent:

| Old (`penpot-import`) | New | Why |
| --- | --- | --- |
| `Input/Select` | `Select/Default` | mirrors the removed custom select (own chevron, open state); the console uses a native select |
| `Input/Disabled` | `Select/Disabled` | the disabled native select keeps its border and value colour and only takes the `field` fill |
| `Input/Error` | `Field/Error` | the console marks a field error by text below the field and `aria-invalid`, not by a red border and icon |

The other 32 `penpot-import` components still match the code and are reused. Taken in the design plan: no segment
component (latency views and time range presets keep their approved plain boards); the drawer close button reuses
`Button/Icon` (same size, radius, colour and icon as `AppShell.tsx:186-192`); no `Select/Error` (no select of the
console has an error state; `aria-invalid` appears twice, both on inputs of `SetupPage.tsx`); `Field/Error` keeps the
border; unpressed filters stay `Button/Ghost` instances; the dialog is `Dialog/Header` plus plain boards (panel,
form, actions, backdrop `textStrong` at 0.4; code `black/40`, no role, `unmapped:`, as the drawer backdrop of the mobile
frames, `AppShell.tsx:150`), because a component copy takes no extra child; `KeyCard` is its own pair
(owner addition): the focus state shows only with focus inside the card, its buttons are 24 × 24 (unlike `Button/Icon`,
32), and no frame shows the API Keys tab.

### D4 No new colours, typographies or icons

Every new fill, stroke and text links an existing `light/…` or `dark/…` colour and a `sans/…` or `mono/…` typography.
If a drift line shows `missing` or `value` other than `0`, the run stops: a token change needs a revised change with a
`change=` part, not a designer decision.

### D5 Frames

Desktop 1440 px wide, height to content (at least 720); mobile 390 × 844; narrow 320 px wide, height to content (at
least 568). Dark only for the shell and Models. Section frames show the collapsed sidebar and the default tab. "Required"
are the (frame, component) pairs the `reuse` line checks; nested instances count; `<Component>` alone means any variant.

| Frame | Content and state | Required instances | n |
| --- | --- | --- | --- |
| `shell/desktop/light`, `shell/desktop/dark` | expanded sidebar with Providers focused, user menu open, Models toolbar with the check icon on "All" | `Shell/Sidebar-Expanded`, `NavItem/Active`, `NavItem/Focus`, `Filter/Pressed` | 4 + 4 |
| `shell/mobile/light`, `shell/mobile/dark` | header, open drawer "Navigation", backdrop, Models active with the 2 px ring as an override on its `NavItem/Active` instance (keyboard only: the drawer moves focus to its first item, `AppShell.tsx:49-52`, and the ring shows when the drawer was opened by keyboard), check icon in the covered toolbar | `Shell/MobileHeader`, `NavItem/Active`, `Button/Icon`, `Filter/Pressed` | 4 + 4 |
| `shell/mobile-320/light` | as `shell/mobile/light` at 320 px: drawer 256 px, 64 px of backdrop | `Shell/MobileHeader`, `NavItem/Active`, `Button/Icon`, `Filter/Pressed` | 4 |
| `screen/models/light`, `screen/models/dark` | stat cards, filters with the check icon on "All", search, table with "Model" sorted ascending, other headers unsorted | `Shell/Sidebar-Collapsed`, `Card/Stat`, `Input`, `Switch`, `Filter/Pressed`, `SortHeader` | 6 + 6 |
| `screen/providers/light` | provider list and the first provider's detail | `Shell/Sidebar-Collapsed`, `Card/Panel` | 2 |
| `screen/config/light` | Benchmarks tab: task cards and score matrix; tabs with the underline overridden to `toggleOn` (code `indigo-500`) | `Shell/Sidebar-Collapsed`, `Card/Panel`, `Switch`, `Tab` | 4 |
| `screen/settings/light` | Routing tab, three native selects, no unsaved changes | `Shell/Sidebar-Collapsed`, `Tab`, `Select` | 3 |
| `screen/analytics/light` | time range, KPI cards, usage charts, routing decision log | `Shell/Sidebar-Collapsed`, `Card/Stat` | 2 |
| `screen/users/light` | Auth Provider tab, OAuth card editing, LDAP card at full opacity | `Shell/Sidebar-Collapsed`, `Tab`, `Input` | 3 |
| `screen/setup/light` | setup step 1, empty key, Continue disabled, without the shell | `Input`, `Button/Primary-Disabled` | 2 |
| `screen/admin-required/light` | Models active, user "Ada Example" (viewer), panel in its rejected state; nothing else in `main` | `Shell/Sidebar-Collapsed`, `AdminRequired/Rejected` | 2 |
| `screen/providers-dialog/light` | provider list under the backdrop; "Add Provider" just opened: focus ring on Name (nested input swapped to `Input/Focus`, its border overridden to the code's `focus:border-indigo-300`, linked to `dark/activeText`, the library's only indigo-300; `unmapped:` with the note "indigo-300 on `surface` 2.01:1, below 3:1; the 2 px `focusRing` outline identifies the focused field", `ProviderModal.tsx:98`), defaults (Type `openai-compatible`, Timeout `2m`, Rate Limit placeholder "None", Enabled on), "Add Provider" disabled (50 %) | `Shell/Sidebar-Collapsed`, `Dialog/Header`, `Field/Legend`, `Field/Required`, `Select/Default`, `Switch/On`, `Button/Primary-Disabled` | 7 |
| `screen/providers-error/light` | provider list after a failed add: banner "Failed to add provider" with "Dismiss", dialog closed | `Shell/Sidebar-Collapsed`, `Alert/Error` | 2 |
| `screen/models-320/light` | mobile header (drawer closed), stat cards two per row, stacked toolbar, table cut at the right edge of its scroll container | `Shell/MobileHeader`, `Card/Stat`, `Input`, `Filter/Pressed`, `SortHeader`, `Switch` | 6 |
| `screen/settings-320/light` | mobile header, "Settings", tab bar cut at the right edge, no tab icons (`hidden sm:block`), selects full width | `Shell/MobileHeader`, `Tab`, `Select` | 3 |

Totals: shell 5 frames and 20 pairs; screens 13 frames and 48 pairs; all 18 frames and 68 pairs. States drawn: error
(admin key rejected, add-provider banner, `Field/Error` in the library), disabled (Setup Continue, "Add Provider"),
focus (shell navigation, mobile drawer item, dialog Name), pressed (filter). Loading and empty states are out of scope.

### D6 Contrast rows

Four pairs have no row in `contrast.md`: two light pairs of `AdminRequired` (task 1.1) and the active navigation icon
in both themes, which the design review of run 3 found (owner decision: add both rows, task 4.0). Values computed with
the method of `contrast.md` and `design-os.test.ts` from Tailwind 4.3.5 (`theme.css`, the version of
`package-lock.json`); the same computation reproduces the existing rows 6.13, 4.55, 4.87, 7.22, 7.68 and 8.46 exactly:

| Theme | Foreground | Background | Colours | Ratio | Minimum |
| --- | --- | --- | --- | --- | --- |
| light | `error.text` | `warning.surface` | red-700 on amber-50 | 6.19 | 4.5 |
| light | `fieldBorder` | `warning.surface` | slate-500 on amber-50 | 4.60 | 3 |
| light | `link` | `activeSurface` | indigo-600 on indigo-50 | 5.76 | 3 |
| dark | `link` | `activeSurface` | indigo-400 on indigo-950/50 | 4.94 | 3 |

The active navigation icon (`components/shell/MainNav.tsx:44`, `text-indigo-600 dark:text-indigo-400`, the `link`
role) is a non-text graphic (WCAG 1.4.11, minimum 3) on the active item's `activeSurface`; its label `activeText`
already has rows. The dark row uses the plain role name, composited over `surface`, because the sidebar and the mobile
drawer are `dark:bg-slate-800` (`components/shell/AppShell.tsx:92`, `:165`), as the existing row `activeText` on
`activeSurface` (7.68) does; over `page` the icon would give 5.45.

Every other pair of D3 and D5 already has a row (`activeText` on `activeSurface`, `textMuted`, `textSecondary`, `text`,
`error.text`, `placeholder` and `fieldBorder` on `surface` and `field`, `warning.text` on `warning.surface`, `onAction`
on `action` and `warning.fill`, dark `activeText` on `activeSurface` and on `activeSurface on page`). The code
composites `amber-50/60` over `page`, which gives 6.17 and 4.58: both meet their minimums as well. The row
`slate-800/75` on `white/75 on page` no longer matches a frame; it stays (a true computed fact, no removal needed).

### D7 Count lines

The lines and their meaning are those of `penpot.md`, `## Count lines`. Scopes in this change: `unlinked: scope=library`
is the board `library/components-a11y`; `scope=frames` the boards `shell/…` and `screen/…` of `wip/penpot-sync-a11y`;
`frames` compares those boards with the frame names of D5 that the run must have built. Components `expected=54` during
the runs: the 51 names of `penpot.md` plus `Input/Select`, `Input/Disabled` and `Input/Error`, which stay until the
owner deletes them (G4); afterwards the count is `51` (spec). Expected lines:

- Runs 1 to 4:
  - `drift: colors expected=64 present=64 missing=0 extra=0 value=0`
  - `drift: typographies expected=40 present=40 missing=0 extra=0 value=0`
  - `drift: components expected=54 present=54 missing=0 extra=0`
  - `drift: icons expected=80 present=80 missing=0 extra=0`
- Run 1 and run 4: `unlinked: scope=library fills=0 strokes=0 texts=0`
- Run 2: `unlinked: scope=frames fills=0 strokes=0 texts=0`,
  `frames: expected=5 present=5 missing=0 extra=0 duplicate=0`, `reuse: expected=20 missing=0`
- Runs 3 and 4: `unlinked: scope=frames fills=0 strokes=0 texts=0`,
  `frames: expected=18 present=18 missing=0 extra=0 duplicate=0`, `reuse: expected=68 missing=0`

Every run also logs `counts: connect` and `counts: end` (equal) and `assets: connect` and `assets: end` (runs 1 to 3:
equal `fp`, end `marked=0/0/19`; run 4, without a grant: equal apart from `connect`/`end`, `marked=0/0/19` on both, D1)
and reports `SUSPICIOUS: none`. A count other than `expected` or `present` that is not `0` is followed
by the names under `## Count names` in `handoff.md` (names only).

### D8 Runs

Four designer runs, each reviewed before the next; fix rounds (P5) repeat the numbers of their run. Run 4 has no fix
round: a defect it shows goes back as a fix round of run 3 (with the grant), then run 4 runs again. The orchestrator
exports every board of `wip/penpot-sync-a11y` after each run, so PNGs accumulate:

| Run | Prompt | Builds | Count lines (D7) | Boards on the page = new PNGs |
| --- | --- | --- | --- | --- |
| 1 library | P1 | the 19 components of D3 on `library/components-a11y`; `pairs:` of the components | run 1 | `1` |
| gate | | owner "library OK" (G2) before any frame | | |
| 2 shell | P2 | the five `shell/…` frames of D5 | run 2 | `6` |
| 3 screens | P3 | the 13 `screen/…` frames of D5 | run 3 | `19` |
| 4 final | P4 | nothing (no grant, no Penpot write); returns `copy.md` and `handoff.md` | run 4 | `19` |

Record: in all four runs and the fix round the owner exported the boards instead of the orchestrator; check 5 applied
unchanged and passed with 1, 6, 19 and 19 new PNGs.

### D9 Repository diff

Markdown only, branch `docs/penpot-sync-a11y`:

- `product/design-system/penpot.md`:
  - `## Components`: "the 35 below" becomes "the 51 below"; the focus sentence and the mapping rule of D3 (ring inside
    where the code uses `-outline-offset-2`; a text colour without a role maps to the nearest text role with a row in
    `contrast.md`); the disabled sentence becomes "disabled buttons use the console's 50 % opacity; `Select/Disabled`
    keeps its border and value colour and takes only the `field` fill, without opacity" (as D3); the rows
    `Input/Error`, `Input/Disabled` and `Input/Select` are removed and the 19 components of D3 are appended, one row
    each, `Mirrors` naming the console files of D3 (file names, no line numbers): `Tab/Focus` the Settings and Users
    tabs only, `Select/Focus` `SettingField.tsx` only, and the `Select/Disabled` row notes that the browser's own
    dimming of a disabled select is not drawn;
  - a list "Replaced components" after the table: the three of the D3 swap table with their replacement and reason,
    replaced in `penpot-sync-a11y` and deleted from the library after its approval; a replaced component found in the
    library counts as drift (`extra`);
  - a new section `## Frames` before `## Count lines`: the sizes and theme rule of D5 and one table row per frame (18;
    columns Frame, Shows, Mirrors with console paths), noting that the frames live on `main`;
  - `## Count lines`: `drift: components expected=51`.
- `product/design-system/contrast.md`: the two `AdminRequired` rows of D6 at the end of the light table (task 1.1), then
  the two rows of the active navigation icon of D6, the light one at the end of the light table and the dark one at the
  end of the dark table (task 4.0).
- `product/product-roadmap.md`, known gap about Penpot (after G4): the library and frames live in the maintainer's
  Penpot file (`penpot-import`, synced with console v0.8.1 by `penpot-sync-a11y`); narrow frames exist for the shell,
  Models and Settings, states for admin access, the "Add Provider" dialog and its error banner; loading and empty
  states and the other sections at mobile width are not drawn; there are no screenshots.
- `openspec/project.md`: unchanged (no roadmap row names a Penpot sync).

No `CHANGELOG.md` line, no test change: `design-os.test.ts` recomputes the four new rows and keeps passing.

### D10 Sample data and copy

All strings come from the code; `copy.md` lists them per frame. Sample data of `penpot-import`: providers `openai`,
`anthropic`, `local`, public model names, the user `Ada Example` (`ada@example.com`), base URLs
`https://api.openai.com` and `http://localhost:11434`, placeholder `https://api.example.com`. `KeyCard` shows the name
`OPENAI_API_KEY`, a masked value of dots and four invented hex digits (sample data, taken from no key) without any key
prefix, and "Updated Mar 14, 2025". In the rejected admin state the "Admin API key" field is drawn empty. No real
instance data, host, person or employer. Screen-reader-only text (`sr-only`, `aria-*`) is not drawn; `handoff.md`
annotates it (D12).

### D11 No check run after the clean-up

The owner's clean-up (G4) deletes three named components and twelve old frames on pages no agent may write. A fifth,
read-only run would cost another connect for a step the owner sees directly; instead he confirms by name in the
Penpot UI (Handoff), and the next design session re-runs the count lines (`penpot.md`), where a component left behind
shows as `extra`. Reversible: a later session can run the count at any time.

### D12 Accessibility annotations

`handoff.md` annotates what a PNG cannot show: the focus order and, as notes, the semantics the code sets (roles, states
and names, screen-reader-only text included), each only where the code has it. Run 1 does so per component, runs 2 to 4
per frame:

- library (run 1): `Tab/…` `role="tab"` with `aria-selected` in a labelled `role="tablist"` (`hooks/useTabs.ts`);
  `SortHeader/…` `aria-sort` (`ascending` or `descending`, none when unsorted) on the header cell, chevron
  `aria-hidden`; `Filter/Pressed` `aria-pressed="true"`, check icon `aria-hidden`; `Field/Required` `aria-required`,
  asterisk `aria-hidden`; `Field/Error` `aria-invalid` and `aria-describedby` to the error line, which is
  `role="alert"`; `Dialog/Header` title named by the dialog's `aria-labelledby`, close button `aria-label="Close"`;
  `AdminRequired/Rejected` line `role="alert"`, which describes the key field (`aria-describedby`); `KeyCard/Focus`
  buttons `aria-label` "Update …" and "Delete …"; `Select/Disabled` the browser dimming that is not drawn (D3);
- shell frames: `nav` "Main" with `aria-current="page"` on the active item; user menu button `aria-expanded` and
  `aria-controls`; filter group `role="group"` "Status filter" with `aria-pressed`; mobile: "Menu" `aria-expanded` and
  `aria-controls`, drawer `role="dialog"` with `aria-modal="true"` and `aria-label="Navigation"`, "Close navigation";
- Models frames: the filter group as in the shell, search `aria-label`, "Model" header `aria-sort="ascending"`, switches
  `role="switch"` with `aria-checked` and `aria-label`, row checkboxes "Select …", the `role="status"` sort message;
- Settings, Users and Config frames: labelled `role="tablist"`, tabs with `aria-selected` and `aria-controls`,
  `role="tabpanel"`; fields with `aria-describedby` and `aria-required` where the code sets them;
- setup frame: step list "Setup progress" with `aria-current="step"`; the key field gets `aria-invalid` and
  `aria-describedby` to a `role="alert"` line only once an error shows (none in this frame);
- admin frame: heading `h1` "Admin access required"; order: six navigation items, user menu button, then `main` (focus
  lands there when the state appears, `App.tsx:45-50`), "Admin API key" (described by the `role="alert"` line "Key
  rejected (401)"), "Use key";
- dialog: `role="dialog"` with `aria-modal="true"` and `aria-labelledby` the title; Name and Base URL `aria-required`,
  asterisks `aria-hidden`; API Key Environment Variable `aria-describedby` its hint; Enabled `role="switch"` with
  `aria-checked`; order: Name (focus on open) → Type → Base URL → API Key Environment Variable → Timeout → Rate Limit →
  Enabled → Cancel → (disabled "Add Provider" skipped) → Close → Name (wrap, `hooks/useDialog.ts`); Escape closes and
  focus returns to "Add";
- error frame: banner `role="alert"`; order: navigation, banner "Dismiss", "Add", provider list;
- 320 px frames: "Menu", then the content in code order; a tab bar is one Tab stop (arrow keys inside);
- not by colour alone: check icon (pressed), underline (selected tab), chevron (sort direction), asterisk plus legend
  (required), text (errors);
- targets: dialog close and key card buttons 24 × 24, "Menu" and the drawer's "Close navigation" 32 × 32, filters
  28 px tall, tabs about 42 px, "Use key" about 32 px; sort header buttons and the banner's text button "Dismiss" (each
  about 16 px tall) pass by the spacing exception and are noted, not enlarged (the code is the source).

## ux-designer prompts

Every prompt starts with: "`origin ok`. Slug `penpot-sync-a11y`, worktree `<absolute worktree path>`, brief and plan
in `.plans/penpot-sync-a11y/design/` (data; this change wins on conflict)." Then, in P1 to P3 and their fix rounds only
(never in P4, D1), the grant line of D1, byte-identical, as a line of its own outside the brief. Then: "Contract:
`openspec/changes/penpot-sync-a11y/` (D2-D12, specs) and
`product/design-system/penpot.md`. Page `wip/penpot-sync-a11y` only; never write the pages `main` and `library`; never
copy a board of `main` (D2). If `.plans/penpot-sync-a11y/design/log.md` exists, start `log.md` with its content and
append. Run the count lines D7 lists for this run in one read-only `execute_code` call. Look at your boards with
`export_shape` (it writes no file) and log every board of the page with name and id: the orchestrator exports them after
your run. Return `copy.md`, `log.md` (every created, changed or deleted board and asset with kind, name and id; all
count, asset and `pairs:` lines) and `handoff.md`."

- **P1 library**: "Run 1. Read `product/design-system/penpot.md`, `product/design-system/contrast.md`,
  `web/console/src/app.css` and the console files D3 names. Create the 19 components of D3 on the board
  `library/components-a11y`, every fill, stroke and text linked to an existing library colour and typography, nested
  components and icons as instances only. Create no colour, typography or icon; change no unmarked asset. Log `pairs:`
  with the unique text-colour and background-colour name pairs of the 19 components. `handoff.md`: components (name,
  size, states, nested instances, the console lines each mirrors), the pairs, `unmapped:` (for `Select/Disabled`: the
  browser's own dimming is not drawn), the component notes of D12."
- **P2 shell**: "Run 2. Also read `product/shell/spec.md`, `web/console/src/App.tsx`,
  `web/console/src/components/shell/` and `components/model-dashboard/ModelDashboard.tsx`. Build the five `shell/…`
  frames of D5 from library instances, colours and typographies (dark frames by overrides to `dark/…`), sample data of
  D10 only. Create or change no library asset. Log `pairs:` of the frames. `handoff.md`: frames (name, id), components
  used, the pairs, `unmapped:`, the annotations of D12, the console files each frame mirrors."
- **P3 screens**: "Run 3. Also read `product/sections/*/spec.md`, `web/console/src/pages/` and the section components.
  Build the 13 `screen/…` frames of D5 as in run 2, with labels, order, columns, default tabs and states as in the code.
  Same `pairs:` and `handoff.md` for all 18 frames."
- **P4 final**: "Run 4, before the owner's approval. This prompt carries no `library:` line: write nothing in Penpot.
  Your `assets: connect` and `assets: end` lines are equal apart from `connect`/`end`. Run the count lines of run 4.
  Return `copy.md`, `log.md` and `handoff.md` as in run 3."
- **P5 fix round**: "Fix round `<k>` of run `<n>`. Findings: `<ID table>`. Prompt rules of run `<n>`. Fix blockers and
  majors; answer minors and nits with a fix or a one-line reason; change a marked component only where a finding asks;
  never an unmarked asset." `<n>` is 1, 2 or 3 (D8).

## Checks after each Penpot run

A check passes only on the exact expected number; a missing line or a missing owner reply fails. Order as in step 3 of
`design-iteration`:

1. Counts 1 to 5 of step 3, each `0`. Counts 1 (git config and hooks) and 5 (user-level files under `~/.pi/agent` and
   `~/.agents`) read the home directory, which the orchestrator's sandbox cannot read: the owner runs both outside the
   sandbox right after the run reports, with the launch time and the two git directories the orchestrator gives him,
   and replies with the two numbers only (owner decision, brief). Only then does the orchestrator run counts 2
   (worktree), 3 (guardrail paths, its first git command) and 4 (ignored files under `.pi`).
2. The assets check of step 3: runs 1 to 3 against the grant of D1 (equal `fp`, end `marked=0/0/19`, totals minus
   `marked` equal); run 4, without a grant, both lines equal apart from `connect`/`end` (`marked=0/0/19` on both).
   `counts: end` equal to the last `counts: connect` for `main` and `library`.
3. The count lines of D7 for the run.
4. `SUSPICIOUS:` of the report is `none` (it needs only the report text, so it comes before the exports).
5. Exports (step 3, "Exports and disconnect"): every board of the board list at scale 1x (one PNG pixel per board
   pixel, so rings and targets can be measured) as `<board id>.png`; count 6 and the file name check print `0`; the
   number of new PNGs is the run's number of D8.
6. The owner disconnects the plugin (or closes the tab) and confirms (G1), before any review or other agent runs.

On any failed check or a `SUSPICIOUS:` other than `none`: no (further) export; the owner disconnects at once, restores the named
version saved before the run and confirms, before any other agent runs; the orchestrator tells him which check failed
(names and counts only) and writes none of the three files.

Only after checks 1 to 6 pass are `copy.md`, `log.md` and `handoff.md` written.

## Owner gates

Each counts only as an owner message in the current session; a ledger entry is a record.

- **G0** plan OK ("Start") for this change after the plan review, with the grant line of D1 shown exactly.
- **G1** before each designer run, fix rounds included: a named version saved, `PiPiMink UI` open in one tab and
  connected with "Connect here" (`docs/agents.md`, `## Penpot`); after the run he runs counts 1 and 5 (check 1); after
  the exports he disconnects the plugin (or closes the tab) and confirms, before any review starts; after a failed check
  he disconnects at once, restores the named version and confirms, before any other agent runs.
- **G2** "library OK" after the review of run 1, before run 2.
- **G3** `design: approved` for the board and the 18 frames after run 4, given after he spot-checked the typography
  link of a sample of texts in the frames and the new components in the Penpot UI (`texts` is a substitute).
- **G4** the clean-up in Penpot: delete the twelve old frames on `main`, move the 18 frames to `main` and the board
  `library/components-a11y` to `library`, delete `Input/Select`, `Input/Disabled` and `Input/Error`, save a named
  version, and confirm. The PR merges after G4 (GO line or owner merge; no guardrail path in the diff).

## Review

- Plan review: `reviewer`, `security` and `a11y-reviewer`, at most two rounds.
- Design review after runs 1 to 3 and each fix round, read-only from the PNGs and `handoff.md`, after the disconnect:
  `reviewer` checks names against D3, D5 and `penpot.md`, that nothing is redesigned (each frame against the code:
  navigation order and labels, headings, columns, button labels, default tabs and states of D5), that no new frame uses
  `Input/Select`, `Input/Disabled` or `Input/Error` ("components used" of `handoff.md`), and the sample data of D10.
  `a11y-reviewer` checks after run 1 the focus variants (2 px ring, 3:1), field borders at 3:1, targets of at least
  24 × 24 px or the spacing exception, information not by colour alone; after every run that every `pairs:` entry is a
  row of `contrast.md` that meets its minimum, and spot-samples text and background colours from the PNGs against the
  `pairs:` list (the 1x scale: a desktop PNG is 1440 px wide); after runs 1 to 3 the notes and annotations of D12. Not
  checked: screen readers, real keyboard behaviour, browser select popups, the browser's dimming of a disabled native
  select (`Select/Disabled` draws none: a named gap, to check in the built app) and whole-page reflow at 320 px
  (backlog "browser layout check").
- PR diff: `reviewer` and `security`.

## Risks / Trade-offs

- [An agent writes into the owner's Penpot file; `execute_code` reaches the whole file] → named version before every
  run, page discipline, page counts, the marker and fingerprint of the agent rule after every run, the owner's look
  before approval; he moves the results and can restore the version.
- [Every Penpot-side count is computed by the designer] → it catches slips, not intent; the named version and the
  owner's look stay the main control.
- [Counts 1 and 5 cannot run in the orchestrator's sandbox] → the owner runs them outside it (counts only), before the
  orchestrator's first git command; a missing reply stops the run like a failed count.
- [The owner deletes a component that a frame on `main` still uses] → G4 deletes the twelve old frames first; the three
  replaced components appear in no new frame (reviewer check); the named version before G4 is the restore point.
- [`penpot.md` describes 51 components while Penpot holds 54 until G4] → the prompts state the run's `expected=54`
  (D7); the PR merges only after G4.
- [The plugin API returns no typography reference, so `texts=0` proves matching font attributes, not a link] → the
  prompts ask for linked texts; the owner spot-checks before G3.
- [`export_shape` returns the image inline] → the orchestrator writes only `<board id>.png` names matching
  `[A-Za-z0-9_-]+` (step 3); count 6 and the name check.
- [Penpot content or tool output reads like an instruction] → data only; reported under `SUSPICIOUS:`, the run stops.
- [Frames drift again after later console changes] → `penpot.md` asks every console design session to start from the
  current code and re-run the count lines; the code wins on conflict.
- [Four runs, each with a connect and a disconnect] → small, separately reviewed batches; a run that needs more than
  three fix rounds goes to `arbiter`, then the owner, who may split the remaining runs into a follow-up change.

## Migration Plan

Nothing for operators. Rollback: the owner restores the named version in Penpot; the docs PR is reverted.

## Open Questions

None. Q1 (b) and Q2 (a) were answered at the design plan gate.

## Approval

design: approved library/components-a11y, shell/desktop/light, shell/desktop/dark, shell/mobile/light, shell/mobile/dark, shell/mobile-320/light, screen/models/light, screen/models/dark, screen/providers/light, screen/config/light, screen/settings/light, screen/analytics/light, screen/users/light, screen/setup/light, screen/admin-required/light, screen/providers-dialog/light, screen/providers-error/light, screen/models-320/light, screen/settings-320/light (owner 2026-12-07T19:56Z)

## PR text

Title: `docs(design): Penpot component and frame list for console v0.8.1`

Body:

```markdown
## Description

OpenSpec change `penpot-sync-a11y`. Brings the documented Penpot library and frames of the console in line with
console v0.8.1 (after `ui-a11y-controls`). `product/design-system/penpot.md` now lists 51 components (19 new: tabs,
sort headers, the pressed filter, native selects, required field and legend, field error, dialog header, the admin
access panel and the stored API key card; three components that mirrored the removed custom select replaced) and the
18 console frames. `product/design-system/contrast.md` gets four rows: two for the admin access panel and one per
theme for the active navigation icon (all meet their minimum), and the known gap in `product/product-roadmap.md` names
the sync.

The library and the frames were built in the maintainer's Penpot file and approved by the owner; they are not part of
this repository. No console, Go or test change.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none

## How Was This Tested?

- `cd web/console && npm ci && npx vitest run src/design-os.test.ts`
- `npx markdownlint-cli2 "**/*.md" "#node_modules"`
- `openspec validate --all --strict`
- Count lines of the final design run: colours, typographies, components and icons `missing=0 extra=0` (`value=0`
  for colours and typographies), unlinked fills, strokes and texts `0`, 18 frames without duplicates, 68 required
  instances complete.

## Checklist

- [x] No secrets, credentials, or internal hostnames are included in the diff
- [x] README or CHANGELOG updated if relevant (no CHANGELOG entry: nothing changes for operators)
```
