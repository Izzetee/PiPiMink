import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect } from 'vitest'
import { patchSettings } from '@/api'
import { SetupPage } from './SetupPage'

vi.mock('@/api', () => ({
  patchSettings: vi.fn(),
  addProvider: vi.fn(),
  addApiKey: vi.fn(),
  setApiKey: vi.fn(),
  discoverModels: vi.fn(),
}))

function setup() {
  render(<SetupPage onComplete={vi.fn()} />)
  return userEvent.setup()
}

const currentStep = () => within(screen.getByRole('list', { name: 'Setup progress' })).getAllByRole('listitem').find((li) => li.getAttribute('aria-current') === 'step')

describe('SetupPage', () => {
  it('Steps', async () => {
    const user = setup()
    const items = within(screen.getByRole('list', { name: 'Setup progress' })).getAllByRole('listitem')
    expect(items).toHaveLength(3)
    expect(currentStep()).toHaveTextContent('Secure')

    await user.click(screen.getByRole('button', { name: 'Skip for now' }))
    expect(currentStep()).toHaveTextContent('Connect')
    expect(items[0]).toHaveTextContent(/done/)
  })

  it('Error text', async () => {
    vi.mocked(patchSettings).mockRejectedValueOnce(new Error('boom'))
    const user = setup()
    const field = screen.getByRole('textbox', { name: 'Set an admin API key' })
    expect(field).not.toHaveAccessibleDescription()
    expect(field).not.toBeInvalid()

    await user.type(field, 'secret-value')
    await user.click(screen.getByRole('button', { name: 'Continue' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('boom')
    expect(field).toHaveAccessibleDescription('boom')
    expect(field).toBeInvalid()
  })

  it('Provider template', async () => {
    const user = setup()
    await user.click(screen.getByRole('button', { name: 'Skip for now' }))
    const group = screen.getByRole('group', { name: 'Provider template' })
    await user.click(within(group).getByRole('button', { name: 'Anthropic' }))
    expect(within(group).getByRole('button', { name: 'Anthropic' })).toHaveAttribute('aria-pressed', 'true')
    expect(within(group).getByRole('button', { name: 'OpenAI' })).toHaveAttribute('aria-pressed', 'false')
    expect(screen.getByLabelText('ANTHROPIC_API_KEY')).toHaveAttribute('type', 'password')
  })
})
