import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect, vi } from 'vitest'
import { SettingField } from './SettingField'
import type { Setting } from '@/types/settings'

describe('SettingField toggle', () => {
  it('is a named switch that reports its state and toggles', async () => {
    const onChange = vi.fn()
    const setting: Setting = {
      key: 'SELECTION_CACHE_ENABLED',
      value: false,
      type: 'toggle',
      label: 'Selection cache',
      description: 'Cache routing decisions',
      required: false,
    }
    render(<SettingField setting={setting} onChange={onChange} />)

    const toggle = screen.getByRole('switch', { name: 'Selection cache' })
    expect(toggle).toHaveAttribute('aria-checked', 'false')

    await userEvent.click(toggle)
    expect(onChange).toHaveBeenCalledWith('SELECTION_CACHE_ENABLED', true)
  })
})

const base = { description: '', required: false }
const providerOptions = [
  { id: 'openai', name: 'OpenAI', apiKeyEnvVars: [], models: [] },
  { id: 'anthropic', name: 'Anthropic', apiKeyEnvVars: [], models: [] },
]

describe('SettingField fields', () => {
  it('Setting description', () => {
    const setting: Setting = { ...base, key: 'BENCHMARK_CONCURRENCY', value: 3, type: 'number', label: 'Benchmark concurrency', description: 'Parallel benchmark requests' }
    render(<SettingField setting={setting} />)
    expect(screen.getByRole('spinbutton', { name: 'Benchmark concurrency' })).toHaveAccessibleDescription('Parallel benchmark requests')
  })

  it('exposes a required setting as required without the asterisk in its name', () => {
    const setting: Setting = { ...base, key: 'DATABASE_URL', value: '', type: 'url', label: 'Database URL', required: true }
    render(<SettingField setting={setting} />)
    expect(screen.getByRole('textbox', { name: 'Database URL' })).toBeRequired()
  })

  it('Provider select', async () => {
    const onChange = vi.fn()
    const setting: Setting = { ...base, key: 'MODEL_SELECTION_PROVIDER', value: 'openai', type: 'provider-select', label: 'Selection provider' }
    render(<SettingField setting={setting} providerOptions={providerOptions} onChange={onChange} />)
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Selection provider' }), 'Anthropic')
    expect(onChange).toHaveBeenCalledWith('MODEL_SELECTION_PROVIDER', 'anthropic')
  })

  it('Model select without provider', () => {
    const setting: Setting = { ...base, key: 'MODEL_SELECTION_MODEL', value: '', type: 'model-select', label: 'Selection model' }
    render(<SettingField setting={setting} providerOptions={providerOptions} />)
    const select = screen.getByRole('combobox', { name: 'Selection model' })
    expect(select).toBeDisabled()
    expect(select).toHaveDisplayValue('Select a provider first')
  })
})
