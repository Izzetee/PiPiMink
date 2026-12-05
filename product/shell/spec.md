# Shell

The frame around every console page: sidebar navigation, user menu, theme toggle and mobile header. Code:
`web/console/src/components/shell/` (`AppShell`, `MainNav`, `UserMenu`), wired in `web/console/src/App.tsx`.

## Purpose

Give one stable place to move between the six areas, to see who is signed in and to switch the theme. The shell wraps
the pages under `/console/`; the setup wizard and the login screen replace it.

## Navigation

Six items in this order, each an icon and a label: Models (`/console/models`), Providers (`/console/providers`),
Config (`/console/config`), Settings (`/console/settings`), Analytics (`/console/analytics`), Users
(`/console/users`). The item whose path prefixes the current location is active (indigo tint and a bar on its left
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
the button with the name, a role badge (`admin` indigo, `operator` amber, `viewer` slate), the theme toggle and "Log
out".

- Without OAuth the shell shows the user "Admin" with role admin. With OAuth it shows the signed-in user; role `admin`
  maps to admin, every other role to viewer.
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

Navigation items are buttons inside a `nav` landmark; the active item is shown by colour and a bar only. The collapsed
sidebar relies on `title` tooltips for labels. The mobile menu button has no text label and no explicit accessible
name. Focus styles come from the browser or from `focus:` rings on individual controls. These are the current facts for
the `a11y-reviewer`, not a promise.
