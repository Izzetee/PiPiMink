# Shell

The frame around every console page: sidebar navigation, user menu, theme toggle and mobile header. Code:
`web/console/src/components/shell/` (`AppShell`, `MainNav`, `UserMenu`), wired in `web/console/src/App.tsx`.

## Purpose

Give one stable place to move between the six areas, to see who is signed in and to switch the theme. The shell wraps
the pages under `/console/`; the setup wizard and the login screen replace it.

## Navigation

Six items in this order, each an icon and a label: Models (`/console/models`), Providers (`/console/providers`),
Config (`/console/config`), Settings (`/console/settings`), Analytics (`/console/analytics`), Users
(`/console/users`). Every signed-in user sees all six, whatever the role. Names differ between nav item, route and
section: Models = `model-dashboard`, Providers = `provider-management`, Config = `config-and-benchmarks` (route
`config`), Users = `auth` (route `users`); Settings and Analytics keep their names. The item whose path prefixes the current location is active (indigo tint and a bar on its left
edge). An unknown path under `/console/` redirects to Models. The nav items can carry a count badge (amber pill); none
is used today.

## Layout

- **Desktop (md and wider)**: a left sidebar, collapsed to icons (64 px) and expanded (224 px) while the pointer is over
  it or keyboard focus is inside it. It holds the logo (square PiPiMink mark, text "PiPiMink" and "Console" when
  expanded), the navigation and the user menu at the bottom. Collapsed items show their label as a tooltip (`title`) for
  pointer users. The sidebar stacks above the fixed bottom bars.
- **Mobile**: the sidebar is hidden. A header with a menu button and the logo opens the same sidebar as a drawer (a
  modal dialog named "Navigation") with a dimmed backdrop and a close button (`X`, 32 by 32 px) in its logo row. The
  backdrop, the close button and Escape close it; choosing an item closes it too. The drawer and its backdrop stack
  above the fixed bottom bars.
- The page content scrolls inside the main area; the shell itself fills the viewport. While a fixed bottom bar (settings
  save bar, model selection bar, benchmark log) is shown, the main area reserves bottom space and scroll padding for it.

## User menu

A button at the bottom of the sidebar: avatar circle with the initial, the name and a chevron. It opens a panel above
the button with the name, a role badge (`admin` indigo, `viewer` slate; the code also styles `operator` amber but never produces
it), the theme toggle and "Log out".

- Without OAuth the shell shows the user "Admin" with role admin. With OAuth it shows the signed-in user; role `admin`
  maps to admin, every other role (the server knows `admin` and `user`) to viewer.
- **Theme toggle**: "Dark mode" or "Light mode" with a moon or sun icon. The choice is kept in the browser
  (`pipimink-theme`); without a stored choice the system preference decides. Dark mode adds the `dark` class to the
  document root; every component carries `dark:` variants.
- **Log out**: calls `POST /auth/logout` and returns to the login screen.

## States

- **Loading**: while the session and the instance status load, a full-screen centred indigo spinner replaces the shell.
- **First run**: an instance without an admin key and without models shows the setup wizard instead (section `setup`).
- **Signed out**: with OAuth enabled and no session, the login screen replaces the shell (section `setup`).
- **Admin access required**: with OAuth enabled, a signed-in user without role `admin` and without a stored admin API
  key sees this state in place of each of the six pages (the pages do not mount and send no admin request); the
  navigation and the user menu stay. It is the amber key prompt panel of the Providers page with a level-one heading
  "Admin access required", the sentence "You are signed in as {name}. This page needs an administrator." and, only when
  the instance reports an admin key, a visible label "Admin API key" above a password field and a "Use key" button that
  stores the key and shows the page without a reload. Admins, browsers with a stored key and instances without OAuth see
  the pages. A key the server rejects (`401`) is removed from the browser unless a new one replaced it meanwhile, and the
  console stays where it is (the state then shows the alert "Key rejected (401)", the key field points to it, and focus
  moves to the page content whenever this state appears or goes away); only a `401` without a stored key leads to `/auth/login`. `/auth/me` is asked without the
  stored key, so the identity is always the session's.
- **Menu open**: the panel fades in (not with reduced motion); it closes after a choice and with Escape.

## Accessibility

Current facts for the `a11y-reviewer`, not a promise. The remaining gap is backlog for the "browser layout check"
(see "Reflow and zoom"); a design must not rely on whole-page reflow.

- **Landmarks and names**: the navigation is a `nav` landmark named "Main"; its items are `button` elements named by
  their visible label, and the item of the current page carries `aria-current="page"`. The mobile menu button is named
  "Menu" and carries `aria-expanded` and `aria-controls`; the drawer is a `role="dialog"` with `aria-modal="true"` named
  "Navigation" and is `inert` while closed. The user menu button carries `aria-expanded` and `aria-controls` (the panel
  is a plain group, not `role="menu"`).
- **Keyboard**: keyboard focus inside the collapsed desktop sidebar expands it (`data-expanded`), so the labels show.
  Opening the drawer moves focus to its first navigation item and makes the header and the page inert; Tab and Shift+Tab
  wrap inside it; Escape closes the innermost open element (the user menu first, then the drawer) and returns focus to
  the button that opened it; the close button and the backdrop do the same. Choosing an item closes the drawer and moves
  focus to the page content (`main`, which shows the focus outline); so does reaching the desktop width. Navigation items
  are buttons, not links.
- **Focus indication**: one `:focus-visible` rule in `app.css` draws a solid 2 px outline in the `focusRing` colour
  (`indigo-600`, `indigo-400` in the dark theme and on the inverse surfaces `SaveBar` and `BenchmarkLog`, which carry
  `data-inverse`) on every focusable element; no component suppresses it. Elements at the edge of a scrolling or
  clipping container draw it inward (`-outline-offset-2`).
- **Focus not obscured (2.4.11)**: the fixed bars carry `data-bottom-bar` (`"tall"` for the open benchmark log); the
  main area then has 7 rem (17 rem for the open log) of padding and scroll padding at the bottom, so a focused control
  scrolls clear of the bar.
- **Section dialogs**: every dialog of the sections is a `role="dialog"` (`alertdialog` for a confirmation without
  fields) with `aria-modal="true"`, named by its title; focus moves to its first control, Tab wraps inside, Escape
  cancels and focus returns to the opener or `main` (`hooks/useDialog.ts`, which the mobile drawer shares for its Tab
  wrap). Details are in the Accessibility line of each section.
- **Icon-only buttons** carry an `aria-label` (a `title` alone does not count); buttons that show a secret carry
  `aria-pressed`, buttons that expand content `aria-expanded`. A static scan in `design-os.test.ts` checks the names.
- **Target size (2.5.8)**: every icon-only button measures at least 24 by 24 px (icon plus padding; the scan reads the
  classes), and the small model configuration switch has an invisible hit area 24 px tall. These pass without change,
  by size or by the spacing exception (estimated from classes, confirmed in the manual pass): the standard 36 by 20 px
  switches (2 px of the 24 px circle lie beyond the track, with no target in that band), the 14 px checkboxes of the
  model table (cell padding keeps 16 px to the next target and the rows are taller than 24 px), the inline Confirm and
  Cancel buttons (about 23 px tall, 6 px apart), the category filter checkboxes inside their labels, and every text
  button of at least `py-1` with `text-xs`.
- **Forms**: every text field, select, text area, checkbox, date and range control has a programmatic name: a visible
  label tied by `htmlFor`/`id`, or an `aria-label` or `aria-labelledby` where the design shows no label (search fields,
  table checkboxes, row selects, the admin key prompts); a caption that names no control is not a `label`. Hints and
  errors shown for one field are its `aria-describedby`; fields marked with an asterisk carry `aria-required` and the
  asterisk is hidden. Every select is a native `select`.
- **Tabs**: the five tab bars (Config, Settings, Auth & Users, model detail panel, latency views) follow the WAI-ARIA
  tabs pattern through `hooks/useTabs.ts`: a named tab list, `aria-selected`, one Tab stop, ArrowLeft and ArrowRight
  (wrapping), Home and End with selection following focus, and a `tabpanel` named by its tab.
- **Tables**: sortable headers hold a button and the sorted header carries `aria-sort`; each model row holds a button
  with `aria-expanded` that expands it; an icon-only header carries text for assistive technology.
- **Pressed states**: filter, time range, template and decision buttons carry `aria-pressed` inside a named group; the
  pressed Models filter and "Custom" show a check icon and the active stat card a dot, so the state is not shown by
  colour alone.
- **Static scan**: `design-os.test.ts` fails an unlabelled control or a `label` without a control, an icon-only header or
  a button whose text is hidden at small widths without a name, an element with a click handler but no button for the
  same action, reduced opacity on text, hover-revealed controls without `focus-within`, a table outside a scrolling
  container, and a fixed width above 288 px without a `max-w-` cap.
- **Status messages**: the full-screen loading spinner is a `role="status"` with the text "Loading".
- **Active state** is shown by colour, a bar and `aria-current`.
- **Motion**: with `prefers-reduced-motion: reduce` transitions and the menu fade-in stop; the spinners keep turning.
- **Reflow and zoom**: the data tables (models, score matrix, users, latency percentiles) scroll sideways inside their
  own container; the static scan keeps fixed widths at or below 288 px (320 px less 2 rem) unless capped. Below 640 px the
  benchmark log is at most the viewport width less 2 rem, the latency and task result name columns are 96 px wide, the
  model configuration list stacks above its form, the judge criterion name field narrows, and the custom date row and
  the admin key prompt rows wrap. The shell hides the sidebar below `md`. Remaining gap: whole-page reflow at 320 px and
  200 % text are not checked in a browser.
