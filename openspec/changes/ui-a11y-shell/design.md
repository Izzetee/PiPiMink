# Design: ui-a11y-shell

## Context

See proposal.md (Why). Facts from the code at the time of planning; `ui-a11y-tokens` (merged before this change)
changes only classes in these files, the switch attributes and `app.css` (focus outline, placeholder, dark variant):

- Shell (`components/shell/`): `MainNav` renders `button` items in an unnamed `nav`; the desktop `aside` widens on
  `onMouseEnter` only; the label `span` stays in the DOM at `w-0 opacity-0` while collapsed, so names exist but are not
  visible to keyboard users; the mobile drawer is translated off-screen while closed but its controls stay focusable;
  the backdrop is a `div` with `onClick`; the open drawer covers the header's menu button, which is `md:hidden`.
  `UserMenu` closes on outside `mousedown` only. `aria-*` and `role` are used 0 times in the console before
  `ui-a11y-tokens`.
- Fixed bars: `SaveBar` (`fixed bottom-0 left-0 right-0 z-40`, full viewport width, so at narrow desktop widths it
  covers the bottom of the sidebar with the user menu), `FloatingActionBar` (`fixed bottom-6`, centred, `z-40`),
  `BenchmarkLog` (`fixed bottom-4 right-4 z-50`, a pill or a panel of about 15rem). They sit inside `main` in the DOM.
  The mobile drawer is `z-50` and earlier in the DOM, so the benchmark log paints over it on a phone. `Settings` adds an
  `h-20` spacer while changes are pending; the models page has none.
- Status: page error banners in `ModelsPage`, `ProvidersPage`, `ConfigPage`, `SettingsPage` and `AnalyticsPage`, three
  setup errors (`keyError`, `providerError`, `discoverError`), `OperationProgress`, `SaveBar` (returns `null` without
  pending changes), page loading spinners in Models, Providers, Config, Settings, Users (`Loader2`), Analytics (a
  spinner with the visible text "Loading analytics...") and the full-screen one in `App.tsx` have no role. Lucide icons
  render with `aria-hidden="true"` by default (`lucide-react` 0.511). A model operation goes to `status: 'completed'`
  for two seconds before `ModelsPage` clears it; a failed start sets the page error.
- Motion: `animate-fade-in` (user menu, selection bar) and `transition-*` classes; no reduced-motion handling.

## Design approval

```text
design: approved waiver 2026-12-05T22:30Z (owner, decision Q1 a of `ui-a11y`; no Penpot frames)
```

The owner waived the `design-iteration` (Penpot first) for the console accessibility work planned as `ui-a11y`, which
this change is part 2 of; the waiver is this change's design approval and answers review finding R1. It covers exactly
these visible changes:

- a close button (the existing `X` icon, styled like the header menu button: `p-1.5` and a 20 px icon, 32 by 32 px) in
  the logo row of the mobile drawer;
- the desktop sidebar expands on keyboard focus as it does on hover;
- extra space below the page content while a fixed bottom bar is shown;
- after a keyboard choice in the drawer or a resize to desktop, the focus outline of `ui-a11y-tokens` on the page
  content area;
- no transitions or fade-in when the system asks for reduced motion.

No layout, spacing, typography or other new component.

## Goals / Non-Goals

**Goals:** the navigation, drawer, user menu, focus-not-obscured, status-message and motion requirements of
`specs/console-accessibility/spec.md`, the Design OS files describing the result, and tests that keep them from
regressing.

**Non-Goals:** screen-reader automation, a focus-trap library, the section-level gaps listed under "Out of scope" in
the proposal. The PR does not claim WCAG 2.2 AA conformance.

## Decisions

- **S1 Navigation** (decided). `nav` gets `aria-label="Main"`; items stay `button` elements (valid with `aria-current`;
  links would couple the shell to the router, backlog); the active item gets `aria-current="page"`; the `title` tooltip
  stays for pointer users. Desktop: `expanded = hovered || focusWithin`; `onFocus` sets focus-within, `onBlur` clears it
  when `relatedTarget` is outside the `aside`; the `aside` carries `data-expanded` so the test can assert the state
  without CSS. The nav items sit in a `px-2` container, so their outline is not clipped.
- **S2 Mobile drawer** (decided).
  - The menu button gets `aria-label="Menu"`, `aria-expanded` and `aria-controls`; the drawer is `role="dialog"`,
    `aria-modal="true"`, `aria-label="Navigation"` and `inert` while closed. While open, the content column (header and
    `main`) is `inert`: the drawer covers the menu button, so focus there would be hidden.
  - Opening moves focus to the first navigation item of the drawer.
  - Containment: one document `keydown` listener, active only while the drawer is open, handles Tab and Escape. Tab on
    the drawer's last focusable element moves focus to its first, Shift+Tab on the first moves it to the last
    (`preventDefault`); the focusable elements are queried in the drawer (`button`, `a[href]`, `input`, `select`,
    `textarea`, `[tabindex]:not([tabindex="-1"])`, not disabled). `inert` already keeps focus out of the page; the wrap
    keeps it out of the browser's address bar as well and is what jsdom can test. No focus-trap library.
  - Escape closes the drawer unless the event is already `defaultPrevented`: the user menu inside the drawer handles
    Escape first (S3) and prevents the default, so one Escape closes the innermost open element.
  - A close button named "Close navigation" in the drawer's logo row serves touch screen-reader users, who have no
    Escape key and cannot reach the backdrop; it is 32 by 32 px (2.5.8 asks for 24).
  - Return focus: Escape, the close button and the backdrop return focus to the menu button. Choosing an item closes
    the drawer and moves focus to `main` (`tabIndex={-1}`, `-outline-offset-2` per `ui-a11y-tokens` D4), the start of
    the new page, instead of the menu button. A `matchMedia('(min-width: 768px)')` listener closes the drawer when the
    viewport reaches the desktop breakpoint, so the content never stays inert on desktop, and moves focus to `main`,
    because the menu button is hidden at that width.
  - Stacking: the backdrop and the drawer get a z-index above 50 (`z-55` and `z-60`), so the benchmark log (`z-50`)
    never paints over the open drawer.
  - `inert` is a React 19 boolean prop.
- **S3 User menu** (decided). Disclosure pattern (`aria-expanded`, `aria-controls` on the button, the panel a plain
  group), not `role="menu"`, which would require arrow-key roving for two buttons. Escape on the open menu (React
  `onKeyDown` on its wrapper) closes it, focuses its button and calls `preventDefault()` so the drawer's listener leaves
  the drawer open.
- **S4 Focus not obscured by the fixed bars, 2.4.11** (decided). The bar roots carry `data-bottom-bar` (`SaveBar`,
  `FloatingActionBar`, the minimised `BenchmarkLog` pill) or `data-bottom-bar="tall"` (the open `BenchmarkLog` panel).
  `app.css` gets `main:has([data-bottom-bar]) { padding-bottom: 7rem; scroll-padding-bottom: 7rem; }` and
  `main:has([data-bottom-bar="tall"]) { padding-bottom: 17rem; scroll-padding-bottom: 17rem; }`: the scroll padding
  keeps a control that receives focus above the bar, the padding lets the last control scroll above it. `:has()` is
  supported by all current engines; the bars render inside `main`. The `h-20` spacer of `Settings` is removed (the rule
  replaces it). The desktop `aside` gets `relative z-50`, so the bars (`z-40`) never cover the sidebar and its user
  menu; the open drawer is above them (S2). Alternative: measuring the bars in JavaScript; rejected, more code for the
  same result.
- **S5 Status messages** (decided).
  - Errors: `role="alert"` on the five page error banners and the three setup errors (alerts are announced when
    inserted).
  - Loading: `role="status"` with an `sr-only` "Loading" text on the Models, Providers, Config, Settings and Users
    spinners and the full-screen spinner of `App.tsx`; `role="status"` on the Analytics loading line, which already has
    visible text. These elements appear together with their text; whether a screen reader announces such an inserted
    status varies, so they meet 4.1.3 by role, and the persistent elements below carry the states that matter.
  - Operations: `ModelDashboard` keeps one `sr-only` `role="status"` element mounted at all times. Its text is the
    operation label while the operation runs ("Tagging models"), `{label} finished` while it is `completed`,
    `{label} failed` while it is `failed`, and empty without an operation. A failed start is announced by the page
    alert. `OperationProgress` itself gets no live region, so the polled numbers are not read out every 1.5 s; its bars
    get `role="progressbar"` with `aria-valuenow` (rounded percent), `aria-valuemin="0"`, `aria-valuemax="100"` and
    `aria-label` "Models" and "Tasks".
  - Settings: `SaveBar` keeps one `sr-only` `role="status"` element mounted at all times with "N unsaved change(s)" or
    "No unsaved changes" (after a save or a discard); the visible bar is still shown only with pending changes. The
    visible count repeats the status text, which is accepted for a short line.
- **S6 Reduced motion: one media block** (decided). `@media (prefers-reduced-motion: reduce) { *:not(.animate-spin),
  ::before, ::after { animation-duration: 0.01ms !important; animation-iteration-count: 1 !important;
  transition-duration: 0.01ms !important; } }` in `app.css`. Spinners keep turning: they signal ongoing work and move
  little. Alternative: `motion-reduce:` variants on about 200 elements; rejected.
- **S7 Tests** (decided). `app.css` and data-attribute assertions extend `design-os.test.ts`. Behaviour tests use
  Testing Library and `user-event` (already dev dependencies): `components/shell/AppShell.test.tsx` (stubs `matchMedia`
  with a controllable listener), `components/model-dashboard/ModelDashboard.test.tsx` (rerenders with an operation),
  `components/model-dashboard/OperationProgress.test.tsx`, `components/settings/SaveBar.test.tsx`,
  `pages/ModelsPage.test.tsx` (mocks `@/api` to reject) and `App.test.tsx` (loading status). jsdom has no CSS and no
  native `inert` behaviour, so tests assert roles, attributes and focus; stacking, padding and real announcements are
  the owner's manual pass (Handoff). No new dependency (no axe).
- **S8 Design OS in the same change** (project rule). `shell/spec.md` Layout, Navigation, User menu and Accessibility
  describe the new behaviour; the Accessibility sections of `model-dashboard` (progress status, error alert, loading
  text, selection bar and log keep focus visible), `provider-management`, `config-and-benchmarks`, `settings` (save bar
  status and space), `analytics`, `auth` (Users loading) and `setup` (error alerts) drop the fixed gaps; remaining gaps
  point to `ui-a11y-sections`; `product-roadmap.md` "Known gaps" no longer names `ui-a11y-shell`.

## Risks / Trade-offs

- [`inert` or `:has()` missing in an old browser] → both are supported by all current engines; without `inert` the Tab
  wrap still keeps focus in the drawer, without `:has()` the bars behave as today.
- [Inserted loading statuses may not be announced] → accepted (S5); the operation and save states use mounted
  elements.
- [17rem of padding while the benchmark log panel is open] → only during a benchmark run with the panel open; the pill
  needs 7rem.
- [jsdom lacks CSS, `inert` and `matchMedia`] → behaviour is asserted through roles, attributes and focus; CSS rules
  through `app.css` assertions; the rest through the owner's manual pass.

## Migration Plan

Console-only; nothing to configure. Rollback: revert the PR.

## PR text

Title: `fix(console): keyboard shell, status messages and reduced motion`

Body:

```markdown
## Description

OpenSpec change `ui-a11y-shell` (part 2 of 2, after `ui-a11y-tokens`): makes the console shell and its status messages
usable with a keyboard and a screen reader.

- Navigation: labelled landmark with `aria-current`; the sidebar expands on keyboard focus.
- Mobile drawer: named menu button with state; the drawer is a modal dialog that is inert while closed, moves focus in,
  wraps Tab, closes with Escape, its backdrop or a new close button and returns focus; choosing an item or reaching the
  desktop width moves focus to the page.
- User menu: exposes its state and closes with Escape.
- Fixed bottom bars no longer hide the focused control: the content area reserves space and scroll padding for them,
  and the sidebar and drawer stack above them.
- Error banners are alerts; loading indicators are status messages; mounted status elements announce model operations
  and unsaved settings; progress bars expose their value.
- Reduced motion stops transitions and the menu fade-in.

Remaining gaps (section dialogs, tabs, sort headers, icon buttons, target size, reflow) are listed in the Design OS
files for `ui-a11y-sections`.

## Type of Change

- [x] Bug fix

## Impact

- Database schema: none
- HTTP API: none
- Environment variable names: none
- providers.json fields: none
- Docker image: none (the embedded console bundle changes)

## How Was This Tested?

cd web/console && npm ci && npm run lint && npx tsc --noEmit && npm test (AppShell, ModelDashboard, OperationProgress,
SaveBar, ModelsPage and App tests, design-os.test.ts app.css rules) && npm run build.
```
