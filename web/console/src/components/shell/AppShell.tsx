import { useCallback, useEffect, useId, useRef, useState } from 'react'
import { Menu, X } from 'lucide-react'
import { MainNav, type NavItem } from './MainNav'
import { UserMenu } from './UserMenu'

export interface AppShellUser {
  name: string
  email?: string
  role?: 'admin' | 'operator' | 'viewer'
  avatarUrl?: string
}

interface AppShellProps {
  children: React.ReactNode
  navigationItems: NavItem[]
  user?: AppShellUser
  onNavigate?: (href: string) => void
  onLogout?: () => void
  onToggleTheme?: () => void
  isDark?: boolean
}

export function AppShell({
  children,
  navigationItems,
  user,
  onNavigate,
  onLogout,
  onToggleTheme,
  isDark,
}: AppShellProps) {
  const [mobileOpen, setMobileOpen] = useState(false)
  const [sidebarHovered, setSidebarHovered] = useState(false)
  const [sidebarFocused, setSidebarFocused] = useState(false)
  const sidebarExpanded = sidebarHovered || sidebarFocused
  const drawerId = useId()
  const drawerRef = useRef<HTMLElement>(null)
  const menuButtonRef = useRef<HTMLButtonElement>(null)
  const mainRef = useRef<HTMLElement>(null)
  const returnFocusTo = useRef<'menu' | 'main' | null>(null)

  const closeDrawer = useCallback((focusTo: 'menu' | 'main') => {
    returnFocusTo.current = focusTo
    setMobileOpen(false)
  }, [])

  // Focus moves after the commit: the content column is inert until then, and the drawer is inert once closed.
  useEffect(() => {
    if (mobileOpen) {
      drawerRef.current?.querySelector<HTMLElement>('nav button')?.focus()
      return
    }
    const target = returnFocusTo.current === 'menu' ? menuButtonRef.current : returnFocusTo.current === 'main' ? mainRef.current : null
    returnFocusTo.current = null
    target?.focus()
  }, [mobileOpen])

  // While the drawer is open: Escape closes it (unless the user menu took it), Tab wraps inside it, and reaching the
  // desktop width closes it, because the menu button is hidden there.
  useEffect(() => {
    if (!mobileOpen) return
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === 'Escape' && !e.defaultPrevented) {
        closeDrawer('menu')
        return
      }
      if (e.key !== 'Tab' || !drawerRef.current) return
      const focusable = [
        ...drawerRef.current.querySelectorAll<HTMLElement>(
          'button, a[href], input, select, textarea, [tabindex]:not([tabindex="-1"])',
        ),
      ].filter((el) => !(el as HTMLButtonElement).disabled)
      const first = focusable[0]
      const last = focusable[focusable.length - 1]
      if (!first || !last) return
      // Focus lost to the body or outside the drawer (an unmounted item): bring it back in.
      if (!drawerRef.current.contains(document.activeElement)) {
        e.preventDefault()
        ;(e.shiftKey ? last : first).focus()
      } else if (e.shiftKey && document.activeElement === first) {
        e.preventDefault()
        last.focus()
      } else if (!e.shiftKey && document.activeElement === last) {
        e.preventDefault()
        first.focus()
      }
    }
    const desktop = window.matchMedia('(min-width: 768px)')
    const onBreakpoint = (e: MediaQueryListEvent) => {
      if (e.matches) closeDrawer('main')
    }
    document.addEventListener('keydown', onKeyDown)
    desktop.addEventListener('change', onBreakpoint)
    return () => {
      document.removeEventListener('keydown', onKeyDown)
      desktop.removeEventListener('change', onBreakpoint)
    }
  }, [mobileOpen, closeDrawer])

  return (
    <div
      className="h-screen flex bg-slate-50 dark:bg-slate-900"
      style={{ fontFamily: "'Inter', system-ui, sans-serif" }}
    >
      {/* Desktop sidebar */}
      <aside
        data-expanded={sidebarExpanded}
        className={`
          relative z-50 hidden md:flex flex-col h-full shrink-0
          bg-white dark:bg-slate-800
          border-r border-slate-200 dark:border-slate-700
          transition-all duration-200 ease-out
          ${sidebarExpanded ? 'w-56' : 'w-16'}
        `}
        onMouseEnter={() => setSidebarHovered(true)}
        onMouseLeave={() => setSidebarHovered(false)}
        onFocus={() => setSidebarFocused(true)}
        onBlur={(e) => {
          if (!e.currentTarget.contains(e.relatedTarget)) setSidebarFocused(false)
        }}
      >
        {/* Logo */}
        <div className="flex items-center gap-2.5 px-4 py-4 border-b border-slate-100 dark:border-slate-700/50 min-h-[56px]">
          <img
            src="/console/pipimink_square_small_split.png"
            alt="PiPiMink"
            className="w-8 h-8 shrink-0"
          />
          <div
            className={`overflow-hidden transition-all duration-200 ${
              sidebarExpanded ? 'opacity-100 w-auto' : 'opacity-0 w-0'
            }`}
          >
            <span className="font-semibold text-sm text-slate-800 dark:text-slate-200 whitespace-nowrap">
              PiPiMink
            </span>
            <span className="block text-[10px] text-slate-500 dark:text-slate-400 whitespace-nowrap leading-tight">
              Console
            </span>
          </div>
        </div>

        {/* Navigation */}
        <div className="flex-1 py-3 overflow-y-auto">
          <MainNav
            items={navigationItems}
            expanded={sidebarExpanded}
            onNavigate={onNavigate}
          />
        </div>

        {/* User menu */}
        <div className="border-t border-slate-100 dark:border-slate-700/50 py-2">
          <UserMenu
            user={user}
            expanded={sidebarExpanded}
            onLogout={onLogout}
            onToggleTheme={onToggleTheme}
            isDark={isDark}
          />
        </div>
      </aside>

      {/* Mobile overlay */}
      {mobileOpen && (
        <div
          data-testid="drawer-backdrop"
          className="fixed inset-0 bg-black/40 z-55 md:hidden"
          onClick={() => closeDrawer('menu')}
        />
      )}

      {/* Mobile drawer */}
      <aside
        ref={drawerRef}
        id={drawerId}
        role="dialog"
        aria-modal="true"
        aria-label="Navigation"
        inert={!mobileOpen}
        className={`
          fixed inset-y-0 left-0 z-60 w-64 flex flex-col
          bg-white dark:bg-slate-800
          border-r border-slate-200 dark:border-slate-700
          transform transition-transform duration-200 ease-out md:hidden
          ${mobileOpen ? 'translate-x-0' : '-translate-x-full'}
        `}
      >
        {/* Logo */}
        <div className="flex items-center gap-2.5 px-4 py-4 border-b border-slate-100 dark:border-slate-700/50">
          <img
            src="/console/pipimink_square_small_split.png"
            alt="PiPiMink"
            className="w-8 h-8 shrink-0"
          />
          <div>
            <span className="font-semibold text-sm text-slate-800 dark:text-slate-200">
              PiPiMink
            </span>
            <span className="block text-[10px] text-slate-500 dark:text-slate-400 leading-tight">
              Console
            </span>
          </div>
          <button
            onClick={() => closeDrawer('menu')}
            aria-label="Close navigation"
            className="ml-auto p-1.5 rounded-md text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-700 transition-colors"
          >
            <X className="w-5 h-5" strokeWidth={1.5} />
          </button>
        </div>

        {/* Navigation */}
        <div className="flex-1 py-3 overflow-y-auto">
          <MainNav
            items={navigationItems}
            expanded
            onNavigate={(href) => {
              closeDrawer('main')
              onNavigate?.(href)
            }}
          />
        </div>

        {/* User menu */}
        <div className="border-t border-slate-100 dark:border-slate-700/50 py-2">
          <UserMenu
            user={user}
            expanded
            onLogout={onLogout}
            onToggleTheme={onToggleTheme}
            isDark={isDark}
          />
        </div>
      </aside>

      {/* Main content */}
      <div inert={mobileOpen} className="flex-1 flex flex-col min-w-0 overflow-hidden">
        {/* Mobile header */}
        <header className="md:hidden flex items-center gap-3 px-4 py-3 border-b border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800">
          <button
            ref={menuButtonRef}
            onClick={() => setMobileOpen(true)}
            aria-label="Menu"
            aria-expanded={mobileOpen}
            aria-controls={drawerId}
            className="p-1.5 rounded-md text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-700 transition-colors"
          >
            <Menu className="w-5 h-5" strokeWidth={1.5} />
          </button>
          <div className="flex items-center gap-2">
            <img
              src="/console/pipimink_square_small_split.png"
              alt="PiPiMink"
              className="w-6 h-6"
            />
            <span className="font-semibold text-sm text-slate-800 dark:text-slate-200">
              PiPiMink
            </span>
          </div>
        </header>

        {/* Page content */}
        <main ref={mainRef} tabIndex={-1} className="flex-1 overflow-auto -outline-offset-2">{children}</main>
      </div>
    </div>
  )
}
