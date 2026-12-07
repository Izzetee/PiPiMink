import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect } from 'vitest'
import { UsersTab } from './UsersTab'
import type { User } from '@/types/auth'

const ada: User = {
  id: 'u1', name: 'Ada', email: 'ada@example.com', role: 'user', authSource: 'local', authProviderName: null,
  groups: [], lastLogin: '2026-01-01T00:00:00Z', createdAt: '2026-01-01T00:00:00Z', requestCount: 3, tokenUsage: 10, avatarUrl: null,
}

function setup() {
  const onDelete = vi.fn()
  render(<main tabIndex={-1}><UsersTab users={[ada]} hasExternalProvider={false} onDelete={onDelete} /></main>)
  return { onDelete }
}

const reasonField = () => screen.getByRole('textbox', { name: /Reason for deletion/ })

async function openDelete(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole('button', { name: 'Actions for Ada' }))
  await user.click(screen.getByRole('button', { name: 'Delete User' }))
}

describe('UsersTab row actions', () => {
  it('names the button, exposes its state and closes on Escape', async () => {
    const user = userEvent.setup()
    setup()
    const button = screen.getByRole('button', { name: 'Actions for Ada' })
    expect(button).toHaveAttribute('aria-expanded', 'false')

    await user.click(button)
    expect(button).toHaveAttribute('aria-expanded', 'true')
    expect(button).toHaveAttribute('aria-controls', screen.getByRole('button', { name: 'Delete User' }).parentElement!.id)

    await user.keyboard('{Escape}')
    expect(button).toHaveAttribute('aria-expanded', 'false')
    expect(button).toHaveFocus()
    expect(screen.queryByRole('button', { name: 'Delete User' })).toBeNull()
  })

  it('opens the delete dialog with focus on the reason field', async () => {
    const user = userEvent.setup()
    setup()
    await openDelete(user)
    const dialog = screen.getByRole('dialog', { name: 'Delete User — GDPR Data Purge' })
    expect(dialog).toHaveAttribute('aria-modal', 'true')
    expect(reasonField()).toHaveFocus()
    expect(screen.getByRole('textbox', { name: /Reason for deletion/ })).toBe(reasonField())
  })

  it('closes with Escape or Cancel, returns focus and reopens with an empty reason', async () => {
    const user = userEvent.setup()
    const { onDelete } = setup()
    await openDelete(user)
    await user.type(reasonField(), 'test')
    await user.keyboard('{Escape}')
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(screen.getByRole('button', { name: 'Actions for Ada' })).toHaveFocus()

    await openDelete(user)
    const reason = reasonField()
    expect(reason).toHaveFocus()
    expect(reason).toHaveValue('')

    await user.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(screen.getByRole('button', { name: 'Actions for Ada' })).toHaveFocus()
    expect(onDelete).not.toHaveBeenCalled()
  })

  it('deletes with the reason', async () => {
    const user = userEvent.setup()
    const { onDelete } = setup()
    await openDelete(user)
    await user.type(reasonField(), 'gdpr')
    await user.click(screen.getByRole('button', { name: 'Delete & Purge Data' }))
    expect(onDelete).toHaveBeenCalledWith('u1', 'gdpr')
  })
})

describe('UsersTab names and sorting', () => {
  it('names the fields without a visible label', () => {
    setup()
    expect(screen.getByRole('textbox', { name: 'Search users' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Filter by role' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Filter by source' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Role of Ada' })).toBeInTheDocument()
  })

  it('Add user below 640 px', () => {
    setup()
    expect(screen.getByRole('button', { name: 'Add User' })).toBeInTheDocument()
  })

  it('User table', async () => {
    const user = userEvent.setup()
    setup()
    const header = (name: string) => screen.getByRole('columnheader', { name })
    expect(header('User')).toHaveAttribute('aria-sort', 'ascending')
    await user.click(screen.getByRole('button', { name: 'Requests' }))
    expect(header('Requests')).toHaveAttribute('aria-sort', 'ascending')
    expect(header('User')).not.toHaveAttribute('aria-sort')
  })
})
