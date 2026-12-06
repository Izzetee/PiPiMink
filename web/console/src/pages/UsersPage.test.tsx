import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect, beforeEach } from 'vitest'
import { UsersPage } from './UsersPage'
import * as authApi from '@/api/auth'

vi.mock('@/api/auth')
vi.mock('@/components/auth', () => ({
  AuthAndUsers: (props: { onChangeUserRole?: (id: string, role: 'admin' | 'user') => void }) => (
    <button onClick={() => props.onChangeUserRole?.('u1', 'admin')}>Change role</button>
  ),
}))

const api = vi.mocked(authApi)

function loadOk() {
  api.fetchAuthProviders.mockResolvedValue([])
  api.fetchUsers.mockResolvedValue([])
  api.fetchGroups.mockResolvedValue([])
  api.fetchAuditLog.mockResolvedValue([])
}

describe('UsersPage errors', () => {
  beforeEach(() => vi.resetAllMocks())

  it('shows a load failure as an alert', async () => {
    loadOk()
    api.fetchAuthProviders.mockRejectedValue(new Error('GET /admin/auth/providers: 500'))

    render(<UsersPage />)

    expect(await screen.findByRole('alert')).toHaveTextContent('GET /admin/auth/providers: 500')
    expect(screen.getByRole('heading', { name: 'Users' })).toBeInTheDocument()
  })

  it('shows a change failure as a dismissible alert', async () => {
    const user = userEvent.setup()
    loadOk()
    api.changeUserRole.mockRejectedValue(new Error('PUT /admin/auth/users/u1/role: 500'))

    render(<main tabIndex={-1} data-testid="main"><UsersPage /></main>)
    await user.click(await screen.findByRole('button', { name: 'Change role' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('PUT /admin/auth/users/u1/role: 500')
    await user.click(screen.getByRole('button', { name: 'Dismiss' }))
    await waitFor(() => expect(screen.queryByRole('alert')).toBeNull())
    expect(screen.getByTestId('main')).toHaveFocus()
  })

  it('renders a repeated message as a new alert element, so it is announced again', async () => {
    const user = userEvent.setup()
    loadOk()
    api.changeUserRole.mockRejectedValue(new Error('PUT /admin/auth/users/u1/role: 500'))

    render(<UsersPage />)
    await user.click(await screen.findByRole('button', { name: 'Change role' }))
    const first = await screen.findByRole('alert')
    await user.click(screen.getByRole('button', { name: 'Change role' }))

    await waitFor(() => expect(screen.getByRole('alert')).not.toBe(first))
    expect(screen.getByRole('alert')).toHaveTextContent('PUT /admin/auth/users/u1/role: 500')
  })
})
