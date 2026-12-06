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
linked. Names are `<Component>/<Variant>`; the 35 below are the complete list. Every fill, stroke and text of a
component is linked to a library colour or typography. Focus variants draw the console's solid 2 px `focusRing`
outline; disabled variants use the console's 50 % opacity. A console class without a role maps to the nearest role and
is listed under `unmapped:` in the designer's handoff.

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
| `Input/Error` | its error state |
| `Input/Disabled` | its disabled state |
| `Input/Select` | select field |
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

## Icons

One component `Icon/<Name>` per `lucide-react` export that the console imports outside tests, named as imported
(`Icon/Cpu`). The count `<i>` is the output of

``find web/console/src \( -name '*.ts' -o -name '*.tsx' \) ! -name '*.test.*' -exec perl -0777 -ne 'print "$1\n" while /import\s*\{([^}]*)\}\s*from\s*.lucide-react./g' {} + | tr ',' '\n' | sed -E 's/ as .*//; s/[[:space:]]//g' | grep -E '^[A-Z]' | sort -u | wc -l | tr -d ' '``

which prints `80` today. The icon shapes come from `web/console/node_modules/lucide-react/dist/esm/icons/`.

## Count lines

One read-only `execute_code` call returns these lines and nothing else; the designer writes the call itself. Run it at
the end of every design session that touches the library and after any token change.

- `drift: colors expected=64 present=<n> missing=<n> extra=<n> value=<n>`
- `drift: typographies expected=40 present=<n> missing=<n> extra=<n> value=<n>`
- `drift: components expected=35 present=<n> missing=<n> extra=<n>`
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
