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
  it. It holds the logo (square PiPiMink mark, text "PiPiMink" and "Console" when expanded), the navigation and the
  user menu at the bottom. Collapsed items show their label as a tooltip (`title`).
- **Mobile**: the sidebar is hidden. A header with a menu button and the logo opens the same sidebar as an overlay with
  a dimmed backdrop; clicking the backdrop closes it.
- The page content scrolls inside the main area; the shell itself fills the viewport.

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
- **Menu open**: the panel fades in; it closes after a choice.

## Accessibility

Current facts for the `a11y-reviewer`, not a promise. The remaining gaps are backlog for the changes `ui-a11y-shell`
(shell keyboard, status messages, focus hidden by the fixed bars, reduced motion) and `ui-a11y-sections` (section
dialogs, tabs, sort headers, icon-button names, target size, reflow); a design must not copy them.

- **Landmarks and names**: navigation items are `button` elements inside a `nav` landmark. Apart from the named toggle
  switches (`role="switch"`) and `aria-hidden` on decorative icons, the console source has no `aria-*` or `role`
  attribute. So the active item carries no `aria-current`, the
  mobile menu button (icon only) has no accessible name, the user menu button has no `aria-expanded` or `aria-haspopup`,
  and neither the user menu panel nor the mobile overlay is a labelled dialog or menu.
- **Keyboard**: the desktop sidebar expands on pointer hover only, so a keyboard user never sees the labels, and the
  collapsed items name themselves with a `title` tooltip that keyboard focus does not show. There is no Escape handling
  in the console (0 uses), so the mobile overlay and the user menu do not close with Escape, and the overlay does not
  move or trap focus.
- **Focus indication**: one `:focus-visible` rule in `app.css` draws a solid 2 px outline in the `focusRing` colour
  (`indigo-600`, `indigo-400` in the dark theme and on the inverse surfaces `SaveBar` and `BenchmarkLog`, which carry
  `data-inverse`) on every focusable element; no component suppresses it. Elements at the edge of a scrolling or
  clipping container draw it inward (`-outline-offset-2`). The fixed bottom bars can still cover a focused element
  (`ui-a11y-shell`).
- **Active state** is shown by colour and a bar only.
- **Motion**: the menu fade-in (`animate-fade-in`) and the spinners (`animate-spin`) have no reduced-motion handling
  (`motion-reduce` is used 0 times).
- **Reflow and zoom**: no spec or check covers 320 px width or 200 % text; the shell hides the sidebar below `md`.
