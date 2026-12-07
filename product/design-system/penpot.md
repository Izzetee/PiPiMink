# Penpot library of the console

How the local library of the Penpot file `PiPiMink UI` mirrors the Design OS tokens, and the read-only count that
shows whether it still does. **Design OS is the source**: a colour or type token changes in `colors.json` or
`typography.json` first, through an OpenSpec change; the Penpot library follows in a later design session. A change made
in Penpot alone counts as drift. Where the code and a frame disagree, the code wins.

The library and the frames live in the maintainer's Penpot file, not in this repository. Only the designer agent
(`ux-designer`) touches Penpot; see `docs/agents.md`, section "Penpot".

## Source rule

- Names are derived mechanically from the token files, so a count needs no list.
- Values come from the Tailwind v4 theme (`web/console/node_modules/tailwindcss/theme.css`, overrides in
  `web/console/src/app.css`; the folder exists after `npm ci`). A token `slate-700/50` is the colour of `slate-700`
  with opacity 0.5; `white` is `#ffffff`.
- Hex method, as in `contrast.md`: OKLCH to OKLab to linear sRGB, clamped, sRGB transfer, rounded to 8 bits. A
  recomputed value matches when each channel is within one step.

## Colours

One library colour per role and theme, named `<theme>/<role>` (for example `light/textStrong`), and one per status
colour, theme and key, named `<theme>/<status>.<key>` (for example `dark/error.fill`), the notation of `contrast.md`.
The names are the keys of `colors.json`: the 22 role keys of `roles.light` and `roles.dark` (44 roles) and the keys
of `status.success`, `status.error` and `status.warning` per theme (20 status colours). Every name carries the sRGB
value and the opacity of its token. The count of all names is the output of

`jq '[.roles[] | keys[]] + [.status[] | .[] | keys[]] | length' product/design-system/colors.json`

which prints `64`. The groups `light` and `dark` hold these colours and no others.

## Typographies

One typography per type step and weight in the sans family, named `sans/<step>/<weight>` (for example
`sans/sm/medium`), and one per step in the mono family at weight normal, named `mono/<step>`. Steps are the keys of
`scale`, weights the keys of `weights` in `typography.json`. A typography carries the family (`Inter` for sans,
`JetBrains Mono` for mono), the size in px, the weight and the line height: unitless `1`, or the px value divided by
the size with two decimals. The matrix is larger than the console's use on purpose: it needs no judgement and no later
addition. The count of all names is the output of

`jq '(.scale|length) * (.weights|length) + (.scale|length)' product/design-system/typography.json`

which prints `40`. The groups `sans` and `mono` hold these typographies and no others.

## Components

Light theme only: dark frames use instances with fill and text overrides to `dark/…` colours, which keeps them
linked. Names are `<Component>/<Variant>`; the 51 below are the complete list. Every fill, stroke and text of a
component is linked to a library colour or typography. Focus variants draw the console's solid 2 px `focusRing`
outline, outside with a 2 px offset, or inside where the code uses `-outline-offset-2`; disabled buttons use the
console's 50 % opacity, while `Select/Disabled` keeps its border and value colour and takes only the `field` fill,
without opacity. A console class without a role maps to the nearest role and is listed under `unmapped:` in the
designer's handoff; a text colour without a role maps to the nearest text role whose pair has a row in `contrast.md`.
Console paths below are relative to `web/console/src/`.

| Component | Mirrors |
| --- | --- |
| `Button/Primary` | primary action button of the sections |
| `Button/Primary-Hover` | its hover state |
| `Button/Primary-Focus` | its keyboard focus state |
| `Button/Primary-Disabled` | its disabled state |
| `Button/Secondary` | neutral bordered button |
| `Button/Danger` | destructive button, `ConfirmDialog.tsx` |
| `Button/Warning` | warning button |
| `Button/Ghost` | text-only button |
| `Button/Icon` | icon-only button |
| `Input/Default` | text field, `settings/SettingField.tsx`, `ProviderModal.tsx` |
| `Input/Focus` | its keyboard focus state |
| `Switch/On` | `role="switch"` button, on (`SettingField.tsx`, `TaskCard.tsx`) |
| `Switch/Off` | the same switch, off |
| `Switch/Focus` | the same switch with keyboard focus |
| `Badge/Admin` | role badge of `UserMenu.tsx`, admin |
| `Badge/Viewer` | role badge of `UserMenu.tsx`, viewer |
| `Badge/Success` | status badge, success |
| `Badge/Error` | status badge, error |
| `Badge/Warning` | status badge, warning |
| `Badge/Count` | count pill of `MainNav.tsx` |
| `Card/Stat` | stat and KPI cards, `StatCards.tsx`, `KpiCards.tsx` |
| `Card/Panel` | section panels |
| `NavItem/Default` | navigation entry, `MainNav.tsx` |
| `NavItem/Active` | the current entry |
| `NavItem/Collapsed` | entry in the collapsed sidebar |
| `NavItem/Focus` | entry with keyboard focus |
| `Alert/Success` | inline status message, success |
| `Alert/Error` | inline status message, error |
| `Alert/Warning` | inline status message, warning |
| `Shell/Sidebar-Collapsed` | collapsed sidebar, `AppShell.tsx` |
| `Shell/Sidebar-Expanded` | expanded sidebar with user menu, `AppShell.tsx`, `UserMenu.tsx` |
| `Shell/MobileHeader` | mobile header with the menu button, `AppShell.tsx` |
| `Tab/Selected` | selected tab with underline, `components/settings/Settings.tsx`, `components/auth/AuthAndUsers.tsx` |
| `Tab/Unselected` | unselected tab, the same files |
| `Tab/Focus` | selected tab with the focus ring inside; the Settings and Users tabs only (`Settings.tsx`, `AuthAndUsers.tsx`, `hooks/useTabs.ts`); the Config tabs draw the ring outside |
| `SortHeader/Ascending` | sortable table header, ascending, `components/model-dashboard/ModelDashboard.tsx` |
| `SortHeader/Descending` | the same header, descending |
| `SortHeader/Unsorted` | the same header, unsorted |
| `SortHeader/Focus` | the same header with keyboard focus |
| `Filter/Pressed` | pressed filter button with a check icon, `ModelDashboard.tsx` |
| `Select/Default` | native select field, `components/settings/SettingField.tsx` |
| `Select/Focus` | its keyboard focus state, `SettingField.tsx` only |
| `Select/Disabled` | its disabled state, `SettingField.tsx`; the browser's own dimming of a disabled select is not drawn |
| `Field/Required` | labelled field with a required asterisk, `components/provider-management/ProviderModal.tsx` |
| `Field/Legend` | "* Required" legend, `ProviderModal.tsx` |
| `Field/Error` | field with an error line below it, `pages/SetupPage.tsx` |
| `Dialog/Header` | dialog title bar with close button, `ProviderModal.tsx`, `components/settings/ApiKeyVault.tsx` |
| `AdminRequired/Key` | admin key panel, `components/shell/AdminRequired.tsx` |
| `AdminRequired/Rejected` | the same panel after a rejected key, `AdminRequired.tsx` |
| `KeyCard/Default` | stored API key card, `ApiKeyVault.tsx` |
| `KeyCard/Focus` | the same card with focus inside and its buttons shown, `ApiKeyVault.tsx` |

Replaced components, still in the library until the owner deletes them after the approval of `penpot-sync-a11y`; one
found in the library after that counts as drift (`extra`):

- `Input/Select`: replaced by `Select/Default`; the console uses a native select, not a custom one.
- `Input/Disabled`: replaced by `Select/Disabled`; a disabled native select keeps its border and value colour and takes
  only the `field` fill.
- `Input/Error`: replaced by `Field/Error`; the console marks a field error by text below the field, not by a red
  border and icon.

## Icons

One component `Icon/<Name>` per `lucide-react` export that the console imports outside tests, named as imported
(`Icon/Cpu`). The count `<i>` is the output of

``find web/console/src \( -name '*.ts' -o -name '*.tsx' \) ! -name '*.test.*' -exec perl -0777 -ne 'print "$1\n" while /import\s*\{([^}]*)\}\s*from\s*.lucide-react./g' {} + | tr ',' '\n' | sed -E 's/ as .*//; s/[[:space:]]//g' | grep -E '^[A-Z]' | sort -u | wc -l | tr -d ' '``

which prints `80` today. The icon shapes come from `web/console/node_modules/lucide-react/dist/esm/icons/`.

## Frames

The console frames are top-level boards on the page `main`, built from instances of the library components; each is
named as below, and the name occurs once. Desktop frames are 1440 px wide with the height to content (at least 720),
mobile frames 390 × 844, narrow frames 320 px wide with the height to content (at least 568). Dark frames exist only for
the shell and Models; the others are light. Section frames show the collapsed sidebar and the default tab. Console paths
are relative to `web/console/src/`.

| Frame | Shows | Mirrors |
| --- | --- | --- |
| `shell/desktop/light` | expanded sidebar with Providers focused, user menu open, Models toolbar | `components/shell/AppShell.tsx`, `MainNav.tsx`, `UserMenu.tsx`, `ModelDashboard.tsx` |
| `shell/desktop/dark` | the same in the dark theme | the same |
| `shell/mobile/light` | mobile header, open navigation drawer, Models behind the backdrop | `AppShell.tsx`, `MainNav.tsx` |
| `shell/mobile/dark` | the same in the dark theme | the same |
| `shell/mobile-320/light` | the same at 320 px width | the same |
| `screen/models/light` | stat cards, filters, search, sorted model table | `pages/ModelsPage.tsx`, `StatCards.tsx`, `ModelDashboard.tsx` |
| `screen/models/dark` | the same in the dark theme | the same |
| `screen/providers/light` | provider list and the first provider's detail | `pages/ProvidersPage.tsx`, `components/provider-management/ProviderList.tsx`, `ProviderDetail.tsx` |
| `screen/config/light` | Benchmarks tab: task cards and score matrix | `pages/ConfigPage.tsx`, `components/config-and-benchmarks/ConfigBenchmarks.tsx`, `BenchmarksTab.tsx`, `ScoreMatrix.tsx` |
| `screen/settings/light` | Routing tab with three native selects | `pages/SettingsPage.tsx`, `components/settings/Settings.tsx`, `SettingField.tsx` |
| `screen/analytics/light` | time range, KPI cards, usage charts, routing decision log | `pages/AnalyticsPage.tsx`, `components/analytics/Analytics.tsx`, `KpiCards.tsx` |
| `screen/users/light` | Auth Provider tab with an OAuth card in edit and an LDAP card | `pages/UsersPage.tsx`, `components/auth/AuthAndUsers.tsx`, `AuthProviderTab.tsx` |
| `screen/setup/light` | setup step 1 with an empty key and Continue disabled, without the shell | `pages/SetupPage.tsx` |
| `screen/admin-required/light` | Models page with the rejected admin key panel | `components/shell/AdminRequired.tsx`, `pages/ModelsPage.tsx` |
| `screen/providers-dialog/light` | "Add Provider" dialog just opened over the provider list | `components/provider-management/ProviderModal.tsx`, `ProviderList.tsx` |
| `screen/providers-error/light` | provider list after a failed add, with the error banner | `pages/ProvidersPage.tsx`, `components/provider-management/ProviderManagement.tsx` |
| `screen/models-320/light` | Models at 320 px width: mobile header, stacked toolbar, table cut at the edge | `pages/ModelsPage.tsx`, `ModelDashboard.tsx`, `AppShell.tsx` |
| `screen/settings-320/light` | Settings at 320 px width: tab bar cut at the edge, full-width selects | `pages/SettingsPage.tsx`, `Settings.tsx`, `AppShell.tsx` |

## Count lines

One read-only `execute_code` call returns these lines and nothing else; the designer writes the call itself. Run it at
the end of every design session that touches the library and after any token change.

- `drift: colors expected=64 present=<n> missing=<n> extra=<n> value=<n>`
- `drift: typographies expected=40 present=<n> missing=<n> extra=<n> value=<n>`
- `drift: components expected=51 present=<n> missing=<n> extra=<n>`
- `drift: icons expected=<i> present=<n> missing=<n> extra=<n>`
- `unlinked: scope=<library|frames> fills=<n> strokes=<n> texts=<n>`

Meaning of the fields:

- `present` counts the assets of the group: colours `light/…` and `dark/…`, typographies `sans/…` and `mono/…`,
  components the names of the table above, icons `Icon/…`.
- `missing` counts expected names that are absent; `extra` counts names in the group that are not expected (for
  components: any component outside the table and `Icon/…`).
- `value` counts colours or typographies whose value differs from the token (tolerance above). Components and icons
  have no value field.
- `unlinked` counts fills and strokes without a library colour in its scope: `library` is the boards that hold the main
  components, `frames` the boards named `shell/…` and `screen/…`. Its `texts` field is a substitute for the typography
  link: it counts the texts in the scope whose font attributes (family, size, weight, line height, letter spacing), in
  any of their ranges, match no library typography. The plugin API returns no typography reference on `Text` or
  `TextRange`, so the link cannot be read back; a detached text with the same attributes passes. The expected value is
  `0`, and the owner spot-checks the real link in the Penpot UI before approval: the design panel shows a library
  typography name, not detached font values.

A design session that draws console frames also reports `frames: expected=<n> present=<n> missing=<n> extra=<n>
duplicate=<n>` (top-level boards named `shell/…` or `screen/…` against the expected set; `duplicate` counts names that
occur more than once) and `reuse: expected=<n> missing=<n>` (frame and required component pairs, and those without a
match). A count other than `expected` or `present` that is not `0` is followed by the offending asset or frame names,
names only.

A healthy library reads `missing=0 extra=0` (and `value=0` where present) on every drift line and `0` on every
`unlinked` line. Any other number is drift: fix it in Penpot, never by editing the token to match.

Console design sessions start from the current code and re-run the count lines before they report.
