import { useEffect, useState } from 'react'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect, beforeEach, afterEach } from 'vitest'
import { App } from './App'
import { apiGet } from '@/api/client'

vi.mock('@/hooks/useTheme', () => ({
  useTheme: () => ({ isDark: false, toggle: vi.fn() }),
}))
vi.mock('@/pages/SetupPage', () => ({ SetupPage: () => <div data-testid="setup-page">Setup</div> }))
vi.mock('@/pages/LoginPage', () => ({ LoginPage: () => <div data-testid="login-page">Login</div> }))
vi.mock('@/pages/ModelsPage', () => ({ ModelsPage: () => null }))
vi.mock('@/pages/ConfigPage', () => ({ ConfigPage: () => null }))
vi.mock('@/pages/SettingsPage', () => ({ SettingsPage: () => null }))
vi.mock('@/pages/AnalyticsPage', () => ({ AnalyticsPage: () => null }))
vi.mock('@/pages/UsersPage', () => ({ UsersPage: () => null }))
// Stub page: requests /providers on mount and on "Reload", like the real page.
vi.mock('@/pages/ProvidersPage', () => ({
  ProvidersPage: function ProvidersPageStub() {
    const [message, setMessage] = useState('')
    const load = () => apiGet('/providers').then(() => setMessage('loaded'), (e: Error) => setMessage(e.message))
    useEffect(() => { void load() }, [])
    return (
      <div data-testid="providers-page">
        <button onClick={() => void load()}>Reload</button>
        <p>{message}</p>
      </div>
    )
  },
}))

let acceptedKey = ''
let authMeKeyHeaders: (string | undefined)[] = []

// Answers like the server: a request with a rejected key is anonymous; the session user is a non-admin.
function serverFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const path = String(input)
  const key = (init?.headers as Record<string, string> | undefined)?.['X-API-Key']
  const json = (body: unknown, status = 200) => Promise.resolve(new Response(JSON.stringify(body), { status }))
  if (path === '/admin/status') {
    return json({ adminKeyConfigured: true, providersConfigured: true, providerCount: 1, modelCount: 1, oauthEnabled: true })
  }
  if (path === '/auth/me') {
    authMeKeyHeaders.push(key)
    if (key) return json({ authenticated: false, oauthEnabled: true })
    return json({ authenticated: true, oauthEnabled: true, user: { id: 'u1', name: 'Ada', email: 'ada@example.com', role: 'user' } })
  }
  if (path === '/providers') return key && key === acceptedKey ? json([]) : json({ error: 'unauthorized' }, 401)
  return json({}, 404)
}

describe('App with the real auth hooks', () => {
  beforeEach(() => {
    localStorage.clear()
    acceptedKey = ''
    authMeKeyHeaders = []
    vi.spyOn(globalThis, 'fetch').mockImplementation(serverFetch)
    window.history.pushState({}, '', '/console/providers')
  })
  afterEach(() => {
    vi.restoreAllMocks()
    window.history.pushState({}, '', '/')
  })

  it('start with a rejected key shows the admin access state, not the sign-in page', async () => {
    localStorage.setItem('pipimink-api-key', 'stale-key')
    const before = window.location.href

    render(<App />)

    expect(await screen.findByRole('heading', { level: 1, name: 'Admin access required' })).toBeInTheDocument()
    expect(screen.queryByTestId('login-page')).toBeNull()
    expect(localStorage.getItem('pipimink-api-key')).toBeNull()
    expect(window.location.href).toBe(before)
    expect(authMeKeyHeaders).toEqual([undefined])
  })

  it('a key rejected after start replaces the page without a reload', async () => {
    const user = userEvent.setup()
    localStorage.setItem('pipimink-api-key', 'good-key')
    acceptedKey = 'good-key'
    const before = window.location.href

    render(<App />)
    await waitFor(() => expect(screen.getByText('loaded')).toBeInTheDocument())

    acceptedKey = ''
    await user.click(screen.getByRole('button', { name: 'Reload' }))

    expect(await screen.findByRole('heading', { level: 1, name: 'Admin access required' })).toBeInTheDocument()
    expect(screen.queryByTestId('providers-page')).toBeNull()
    expect(screen.queryByTestId('login-page')).toBeNull()
    expect(screen.getAllByText(/Ada/).length).toBeGreaterThan(0)
    expect(window.location.href).toBe(before)
    // The rejection is announced and tied to the key field; focus moved to the page content, not lost to the body.
    expect(screen.getByRole('alert')).toHaveTextContent('Key rejected (401)')
    expect(screen.getByLabelText('Admin API key')).toHaveAccessibleDescription('Key rejected (401)')
    expect(document.querySelector('main')).toHaveFocus()
  })
})
