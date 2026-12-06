import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { App } from './App'
import { vi, describe, it, expect, afterEach, beforeEach } from 'vitest'

// Mock all hooks and heavy page components
vi.mock('@/hooks/useAuth', () => ({
  useAuth: vi.fn(),
}))
vi.mock('@/hooks/useSetupStatus', () => ({
  useSetupStatus: vi.fn(),
}))
vi.mock('@/hooks/useTheme', () => ({
  useTheme: () => ({ isDark: false, toggle: vi.fn() }),
}))
vi.mock('@/pages/SetupPage', () => ({
  SetupPage: () => <div data-testid="setup-page">Setup</div>,
}))
vi.mock('@/pages/LoginPage', () => ({
  LoginPage: () => <div data-testid="login-page">Login</div>,
}))
vi.mock('@/pages/ModelsPage', () => ({
  ModelsPage: () => <div data-testid="models-page">Models</div>,
}))
// Stub remaining pages to avoid import overhead
vi.mock('@/pages/ProvidersPage', () => ({ ProvidersPage: () => <div data-testid="providers-page">Providers</div> }))
vi.mock('@/pages/ConfigPage', () => ({ ConfigPage: () => <div data-testid="config-page">Config</div> }))
vi.mock('@/pages/SettingsPage', () => ({ SettingsPage: () => <div data-testid="settings-page">Settings</div> }))
vi.mock('@/pages/AnalyticsPage', () => ({ AnalyticsPage: () => <div data-testid="analytics-page">Analytics</div> }))
vi.mock('@/pages/UsersPage', () => ({ UsersPage: () => <div data-testid="users-page">Users</div> }))

import { useAuth } from '@/hooks/useAuth'
import { useSetupStatus } from '@/hooks/useSetupStatus'

const mockUseAuth = vi.mocked(useAuth)
const mockUseSetupStatus = vi.mocked(useSetupStatus)

describe('App', () => {
  beforeEach(() => localStorage.clear())
  afterEach(() => {
    vi.restoreAllMocks()
    window.history.pushState({}, '', '/')
  })

  it('shows loading spinner initially', () => {
    mockUseAuth.mockReturnValue({
      user: null, isAuthenticated: false, oauthEnabled: false,
      isLoading: true, logout: vi.fn(),
    })
    mockUseSetupStatus.mockReturnValue({
      needsSetup: false, status: null, isLoading: true, refetch: vi.fn(),
    })

    render(<App />)
    // Loader2 renders an SVG with the animate-spin class
    expect(document.querySelector('.animate-spin')).toBeTruthy()
    expect(screen.getByRole('status')).toHaveTextContent('Loading')
  })

  it('shows SetupPage when needsSetup', () => {
    mockUseAuth.mockReturnValue({
      user: null, isAuthenticated: false, oauthEnabled: false,
      isLoading: false, logout: vi.fn(),
    })
    mockUseSetupStatus.mockReturnValue({
      needsSetup: true,
      status: { adminKeyConfigured: false, providersConfigured: false, providerCount: 0, modelCount: 0, oauthEnabled: false },
      isLoading: false, refetch: vi.fn(),
    })

    render(<App />)
    expect(screen.getByTestId('setup-page')).toBeTruthy()
  })

  it('shows LoginPage when OAuth + unauthenticated', () => {
    mockUseAuth.mockReturnValue({
      user: null, isAuthenticated: false, oauthEnabled: true,
      isLoading: false, logout: vi.fn(),
    })
    mockUseSetupStatus.mockReturnValue({
      needsSetup: false, status: null, isLoading: false, refetch: vi.fn(),
    })

    render(<App />)
    expect(screen.getByTestId('login-page')).toBeTruthy()
  })

  it('shows AppShell when authenticated', () => {
    mockUseAuth.mockReturnValue({
      user: { id: '1', name: 'Admin', email: 'a@b.com', role: 'admin' },
      isAuthenticated: true, oauthEnabled: true,
      isLoading: false, logout: vi.fn(),
    })
    mockUseSetupStatus.mockReturnValue({
      needsSetup: false, status: null, isLoading: false, refetch: vi.fn(),
    })

    render(<App />)
    // Should render the models page (default route)
    expect(screen.getByTestId('models-page')).toBeTruthy()
  })

  describe('admin access state', () => {
    const PAGES: [string, string][] = [
      ['/console/models', 'models-page'],
      ['/console/providers', 'providers-page'],
      ['/console/config', 'config-page'],
      ['/console/settings', 'settings-page'],
      ['/console/analytics', 'analytics-page'],
      ['/console/users', 'users-page'],
    ]

    function setup(opts: { role: 'admin' | 'user'; oauthEnabled?: boolean; adminKeyConfigured?: boolean; name?: string; path: string }) {
      mockUseAuth.mockReturnValue({
        user: { id: '1', name: opts.name ?? 'Ada', email: 'ada@example.com', role: opts.role },
        isAuthenticated: true, oauthEnabled: opts.oauthEnabled ?? true,
        isLoading: false, logout: vi.fn(),
      })
      mockUseSetupStatus.mockReturnValue({
        needsSetup: false,
        status: {
          adminKeyConfigured: opts.adminKeyConfigured ?? true, providersConfigured: true,
          providerCount: 1, modelCount: 1, oauthEnabled: opts.oauthEnabled ?? true,
        },
        isLoading: false, refetch: vi.fn(),
      })
      window.history.pushState({}, '', opts.path)
      return render(<App />)
    }

    it.each(PAGES)('replaces %s for a non-admin without key', (path, testId) => {
      setup({ role: 'user', path })
      expect(screen.getByRole('heading', { level: 1, name: 'Admin access required' })).toBeInTheDocument()
      expect(screen.queryByTestId(testId)).toBeNull()
      expect(screen.getAllByRole('navigation', { name: 'Main' }).length).toBeGreaterThan(0)
      for (const nav of screen.getAllByRole('navigation', { name: 'Main' })) {
        expect(nav.querySelectorAll('a, button').length).toBe(6)
      }
    })

    it.each(PAGES)('shows %s for an admin', (path, testId) => {
      setup({ role: 'admin', path })
      expect(screen.getByTestId(testId)).toBeInTheDocument()
      expect(screen.queryByRole('heading', { name: 'Admin access required' })).toBeNull()
    })

    it('shows the page when a key is stored', () => {
      localStorage.setItem('pipimink-api-key', 'your-api-key')
      setup({ role: 'user', path: '/console/providers' })
      expect(screen.getByTestId('providers-page')).toBeInTheDocument()
      expect(screen.queryByRole('heading', { name: 'Admin access required' })).toBeNull()
    })

    it('shows the page when OAuth is disabled', () => {
      setup({ role: 'user', oauthEnabled: false, path: '/console/providers' })
      expect(screen.getByTestId('providers-page')).toBeInTheDocument()
    })

    it('names the user and offers the key field', () => {
      setup({ role: 'user', path: '/console/providers' })
      expect(screen.getByRole('heading', { level: 1, name: 'Admin access required' })).toBeInTheDocument()
      expect(screen.getAllByText(/Ada/).length).toBeGreaterThan(0)
      const field = screen.getByLabelText('Admin API key')
      expect(field).toHaveAttribute('type', 'password')
      expect(screen.getByRole('button', { name: 'Use key' })).toBeInTheDocument()
      expect(screen.queryByTestId('providers-page')).toBeNull()
    })

    it('has no key field when the instance has no admin key', () => {
      setup({ role: 'user', adminKeyConfigured: false, path: '/console/providers' })
      expect(screen.getByRole('heading', { level: 1, name: 'Admin access required' })).toBeInTheDocument()
      expect(screen.queryByLabelText('Admin API key')).toBeNull()
      expect(screen.queryByRole('button', { name: 'Use key' })).toBeNull()
    })

    it('stores the key and shows the page without a reload', async () => {
      const user = userEvent.setup()
      setup({ role: 'user', path: '/console/providers' })
      await user.type(screen.getByLabelText('Admin API key'), 'your-api-key')
      await user.click(screen.getByRole('button', { name: 'Use key' }))
      expect(localStorage.getItem('pipimink-api-key')).toBe('your-api-key')
      expect(screen.getByTestId('providers-page')).toBeInTheDocument()
    })

    it('ignores an empty key', async () => {
      const user = userEvent.setup()
      setup({ role: 'user', path: '/console/providers' })
      await user.type(screen.getByLabelText('Admin API key'), '   ')
      await user.click(screen.getByRole('button', { name: 'Use key' }))
      expect(localStorage.getItem('pipimink-api-key')).toBeNull()
      expect(screen.getByRole('heading', { name: 'Admin access required' })).toBeInTheDocument()
    })
  })
})
