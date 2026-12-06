import { act, fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { BarChart3, Cpu, Network, Settings, Users, Wrench } from 'lucide-react'
import { AppShell } from './AppShell'
import type { NavItem } from './MainNav'

const ITEMS: NavItem[] = [
  { label: 'Models', href: '/console/models', icon: Cpu },
  { label: 'Providers', href: '/console/providers', icon: Network },
  { label: 'Config', href: '/console/config', icon: Wrench },
  { label: 'Settings', href: '/console/settings', icon: Settings },
  { label: 'Analytics', href: '/console/analytics', icon: BarChart3 },
  { label: 'Users', href: '/console/users', icon: Users },
].map((i) => ({ ...i, isActive: i.href === '/console/providers' }))

let fireBreakpoint: (matches: boolean) => void

beforeEach(() => {
  // jsdom has no matchMedia; the shell listens to the desktop breakpoint while the drawer is open.
  const listeners = new Set<(e: { matches: boolean }) => void>()
  vi.stubGlobal('matchMedia', (media: string) => ({
    matches: false,
    media,
    addEventListener: (_: string, l: (e: { matches: boolean }) => void) => listeners.add(l),
    removeEventListener: (_: string, l: (e: { matches: boolean }) => void) => listeners.delete(l),
  }))
  fireBreakpoint = (matches) => act(() => listeners.forEach((l) => l({ matches })))
})

afterEach(() => vi.unstubAllGlobals())

function setup(onNavigate = vi.fn()) {
  const user = userEvent.setup()
  render(
    <AppShell navigationItems={ITEMS} user={{ name: 'Admin', role: 'admin' }} onNavigate={onNavigate} isDark={false}>
      <p>Page</p>
    </AppShell>,
  )
  return {
    user,
    onNavigate,
    sidebar: screen.getByRole('complementary'),
    drawer: screen.getByRole('dialog', { name: 'Navigation' }),
    menuButton: screen.getByRole('button', { name: 'Menu' }),
    main: screen.getByRole('main'),
  }
}

const openDrawer = async (s: ReturnType<typeof setup>) => s.user.click(s.menuButton)

describe('sidebar navigation', () => {
  it('marks the current page and no other item with aria-current', () => {
    const { sidebar } = setup()
    const nav = within(sidebar).getByRole('navigation', { name: 'Main' })
    const current = within(nav).getAllByRole('button').filter((b) => b.getAttribute('aria-current') === 'page')
    expect(current.map((b) => b.textContent)).toEqual(['Providers'])
  })

  it('names each item by its label while collapsed', () => {
    const { sidebar } = setup()
    expect(sidebar).toHaveAttribute('data-expanded', 'false')
    const nav = within(sidebar).getByRole('navigation', { name: 'Main' })
    for (const item of ITEMS) expect(within(nav).getByRole('button', { name: item.label })).toBeInTheDocument()
  })

  it('expands on keyboard focus and collapses when focus leaves', async () => {
    const { user, sidebar } = setup()
    await user.tab()
    expect(within(sidebar).getByRole('button', { name: 'Models' })).toHaveFocus()
    expect(sidebar).toHaveAttribute('data-expanded', 'true')
    act(() => (document.activeElement as HTMLElement).blur())
    expect(sidebar).toHaveAttribute('data-expanded', 'false')
  })

  it('keeps the sidebar expanded while the pointer is over it, even after focus leaves', async () => {
    const { user, sidebar } = setup()
    await user.hover(sidebar)
    await user.tab()
    act(() => (document.activeElement as HTMLElement).blur())
    expect(sidebar).toHaveAttribute('data-expanded', 'true')
    await user.unhover(sidebar)
    expect(sidebar).toHaveAttribute('data-expanded', 'false')
  })
})

describe('mobile drawer', () => {
  it('is inert while closed and its menu button reports the state', () => {
    const { drawer, menuButton } = setup()
    expect(drawer).toHaveAttribute('inert')
    expect(drawer).toHaveAttribute('aria-modal', 'true')
    expect(menuButton).toHaveAttribute('aria-expanded', 'false')
    expect(menuButton).toHaveAttribute('aria-controls', drawer.id)
  })

  it('opens with focus on the first navigation item and the content behind it inert', async () => {
    const s = setup()
    await openDrawer(s)
    expect(s.menuButton).toHaveAttribute('aria-expanded', 'true')
    expect(s.drawer).not.toHaveAttribute('inert')
    expect(within(s.drawer).getByRole('button', { name: 'Models' })).toHaveFocus()
    expect(s.main.closest('[inert]')).not.toBeNull()
    expect(s.menuButton.closest('[inert]')).not.toBeNull()
  })

  it('wraps Tab and Shift+Tab inside the open drawer', async () => {
    const s = setup()
    await openDrawer(s)
    const buttons = within(s.drawer).getAllByRole('button')
    const first = within(s.drawer).getByRole('button', { name: 'Close navigation' })
    const last = buttons[buttons.length - 1] as HTMLElement
    expect(buttons[0]).toBe(first)
    act(() => last.focus())
    await s.user.keyboard('{Tab}')
    expect(first).toHaveFocus()
    await s.user.keyboard('{Shift>}{Tab}{/Shift}')
    expect(last).toHaveFocus()
  })

  it('closes with Escape and returns focus to the menu button', async () => {
    const s = setup()
    await openDrawer(s)
    await s.user.keyboard('{Escape}')
    expect(s.menuButton).toHaveAttribute('aria-expanded', 'false')
    expect(s.menuButton).toHaveFocus()
    expect(s.drawer).toHaveAttribute('inert')
  })

  it('closes with the close button and returns focus to the menu button', async () => {
    const s = setup()
    await openDrawer(s)
    await s.user.click(within(s.drawer).getByRole('button', { name: 'Close navigation' }))
    expect(s.menuButton).toHaveAttribute('aria-expanded', 'false')
    expect(s.menuButton).toHaveFocus()
  })

  it('closes with the backdrop and returns focus to the menu button', async () => {
    const s = setup()
    await openDrawer(s)
    await s.user.click(screen.getByTestId('drawer-backdrop'))
    expect(s.menuButton).toHaveAttribute('aria-expanded', 'false')
    expect(s.menuButton).toHaveFocus()
  })

  it('closes on choosing an item and moves focus to the page content', async () => {
    const s = setup()
    await openDrawer(s)
    await s.user.click(within(s.drawer).getByRole('button', { name: 'Settings' }))
    expect(s.onNavigate).toHaveBeenCalledWith('/console/settings')
    expect(s.menuButton).toHaveAttribute('aria-expanded', 'false')
    expect(s.main).toHaveFocus()
  })

  it('closes at the desktop breakpoint and moves focus to the page content', async () => {
    const s = setup()
    await openDrawer(s)
    fireBreakpoint(true)
    expect(s.menuButton).toHaveAttribute('aria-expanded', 'false')
    expect(s.main.closest('[inert]')).toBeNull()
    expect(s.main).toHaveFocus()
  })

  it('stays open when the breakpoint event reports a narrow viewport', async () => {
    const s = setup()
    await openDrawer(s)
    fireBreakpoint(false)
    expect(s.menuButton).toHaveAttribute('aria-expanded', 'true')
  })
})

describe('user menu', () => {
  it('exposes its state and closes with Escape, returning focus to its button', async () => {
    const { user, sidebar } = setup()
    const button = within(sidebar).getByRole('button', { name: 'Admin' })
    expect(button).toHaveAttribute('aria-expanded', 'false')
    await user.click(button)
    expect(button).toHaveAttribute('aria-expanded', 'true')
    expect(button).toHaveAttribute('aria-controls')
    expect(within(sidebar).getByRole('button', { name: 'Dark mode' })).toBeInTheDocument()
    expect(within(sidebar).getByRole('button', { name: 'Log out' })).toBeInTheDocument()
    await user.keyboard('{Escape}')
    expect(button).toHaveAttribute('aria-expanded', 'false')
    expect(within(sidebar).queryByRole('button', { name: 'Log out' })).toBeNull()
    expect(button).toHaveFocus()
  })

  it('returns focus to its button after a theme choice, so Tab and Shift+Tab stay in the drawer', async () => {
    const onToggleTheme = vi.fn()
    const user = userEvent.setup()
    render(
      <AppShell navigationItems={ITEMS} user={{ name: 'Admin' }} onToggleTheme={onToggleTheme}>
        <p>Page</p>
      </AppShell>,
    )
    await user.click(screen.getByRole('button', { name: 'Menu' }))
    const drawer = screen.getByRole('dialog', { name: 'Navigation' })
    const button = within(drawer).getByRole('button', { name: 'Admin' })
    await user.click(button)
    await user.click(within(drawer).getByRole('button', { name: 'Dark mode' }))
    expect(onToggleTheme).toHaveBeenCalled()
    expect(button).toHaveFocus()
    await user.keyboard('{Tab}')
    expect(within(drawer).getByRole('button', { name: 'Close navigation' })).toHaveFocus()
    await user.keyboard('{Shift>}{Tab}{/Shift}')
    expect(button).toHaveFocus()
  })

  it('brings lost focus back into the drawer on Tab and Shift+Tab', async () => {
    const s = setup()
    await openDrawer(s)
    const buttons = within(s.drawer).getAllByRole('button')
    act(() => (document.activeElement as HTMLElement).blur())
    expect(document.body).toHaveFocus()
    await s.user.keyboard('{Tab}')
    expect(buttons[0]).toHaveFocus()
    act(() => (document.activeElement as HTMLElement).blur())
    await s.user.keyboard('{Shift>}{Tab}{/Shift}')
    expect(buttons[buttons.length - 1]).toHaveFocus()
  })

  it('closes when focus tabs out of the open menu', async () => {
    const { user, sidebar } = setup()
    const button = within(sidebar).getByRole('button', { name: 'Admin' })
    await user.click(button)
    await user.keyboard('{Tab}{Tab}{Tab}')
    expect(button).toHaveAttribute('aria-expanded', 'false')
  })

  it('takes the Escape of the drawer first: the menu closes, the drawer stays open', async () => {
    const s = setup()
    await openDrawer(s)
    const button = within(s.drawer).getByRole('button', { name: 'Admin' })
    await s.user.click(button)
    expect(button).toHaveAttribute('aria-expanded', 'true')
    await s.user.keyboard('{Escape}')
    expect(button).toHaveAttribute('aria-expanded', 'false')
    expect(button).toHaveFocus()
    expect(s.menuButton).toHaveAttribute('aria-expanded', 'true')
    await s.user.keyboard('{Escape}')
    expect(s.menuButton).toHaveAttribute('aria-expanded', 'false')
  })

  it('still closes on a click outside', async () => {
    const { user, sidebar } = setup()
    const button = within(sidebar).getByRole('button', { name: 'Admin' })
    await user.click(button)
    fireEvent.mouseDown(document.body)
    expect(button).toHaveAttribute('aria-expanded', 'false')
  })
})
