import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/api', () => ({
  fetchModels: vi.fn(),
  toggleModel: vi.fn(),
  discoverModels: vi.fn(),
  tagModels: vi.fn(),
  fetchTagStatus: vi.fn().mockResolvedValue({ status: 'idle' }),
  benchmarkModels: vi.fn(),
  fetchBenchmarkStatus: vi.fn().mockResolvedValue({ status: 'idle' }),
  resetModel: vi.fn(),
  deleteModel: vi.fn(),
  updateModelReasoning: vi.fn(),
  fetchModelBenchmarkResults: vi.fn(),
  getApiKey: vi.fn().mockReturnValue('x'),
  setApiKey: vi.fn(),
}))

import { discoverModels, fetchBenchmarkStatus, fetchModels, fetchTagStatus } from '@/api'
import { ModelsPage } from './ModelsPage'

const idle = { status: 'idle', total: 0, completed: 0, currentModel: '', startedAt: '' } as const
const running = { ...idle, status: 'running', total: 4, completed: 1, currentModel: 'm1' } as const
const empty = { models: [], stats: { total: 0, enabled: 0, taggedAndEnabled: 0, disabled: 0, discovered: 0, benchmarked: 0 } }

describe('ModelsPage', () => {
  beforeEach(() => {
    vi.mocked(fetchModels).mockReset()
    vi.mocked(discoverModels).mockReset()
    vi.mocked(fetchTagStatus).mockReset().mockResolvedValue(idle)
    vi.mocked(fetchBenchmarkStatus).mockReset().mockResolvedValue(idle)
  })

  it('shows a loading status first', () => {
    vi.mocked(fetchModels).mockReturnValue(new Promise(() => {}))
    render(<ModelsPage />)
    expect(screen.getByRole('status')).toHaveTextContent('Loading')
  })

  it('announces a load error as an alert', async () => {
    vi.mocked(fetchModels).mockRejectedValue(new Error('boom'))
    render(<ModelsPage />)
    expect(await screen.findByRole('alert')).toHaveTextContent('boom')
  })
})

describe('ModelsPage operation announcements', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.mocked(fetchModels).mockReset().mockResolvedValue(empty)
    vi.mocked(discoverModels).mockReset()
    vi.mocked(fetchTagStatus).mockReset().mockResolvedValue(idle)
    vi.mocked(fetchBenchmarkStatus).mockReset().mockResolvedValue(idle)
  })
  afterEach(() => vi.useRealTimers())

  const loaded = async () => {
    render(<ModelsPage />)
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0)
    })
  }
  const advance = (ms: number) =>
    act(async () => {
      await vi.advanceTimersByTimeAsync(ms)
    })

  it('announces a finished discovery, then clears the status', async () => {
    vi.mocked(discoverModels).mockResolvedValue({ providers: 1, discovered: 2 })
    await loaded()
    fireEvent.click(screen.getByRole('button', { name: 'Discover' }))
    expect(screen.getByRole('status')).toHaveTextContent('Discovering models')
    await advance(0)
    expect(screen.getByRole('status')).toHaveTextContent('Discovering models finished')
    await advance(2000)
    expect(screen.getByRole('status')).toHaveTextContent('')
  })

  it('announces a failed discovery as failed, not finished', async () => {
    vi.mocked(discoverModels).mockRejectedValue(new Error('no providers'))
    await loaded()
    fireEvent.click(screen.getByRole('button', { name: 'Discover' }))
    await advance(0)
    expect(screen.getByRole('status')).toHaveTextContent('Discovering models failed')
    expect(screen.getByRole('status')).not.toHaveTextContent('finished')
    await advance(2000)
    expect(screen.getByRole('status')).toHaveTextContent('')
  })

  it('announces a polled operation the server reports as failed', async () => {
    vi.mocked(fetchTagStatus).mockResolvedValueOnce(running).mockResolvedValue({ ...running, status: 'failed' })
    await loaded()
    expect(screen.getByRole('status')).toHaveTextContent('Tagging models')
    await advance(1500)
    expect(screen.getByRole('status')).toHaveTextContent('Tagging models failed')
  })

  it('announces a polling failure once as failed, without an alert, and stops polling', async () => {
    vi.mocked(fetchTagStatus).mockResolvedValueOnce(running).mockRejectedValue(new Error('down'))
    await loaded()
    expect(screen.getByRole('status')).toHaveTextContent('Tagging models')
    await advance(1500)
    expect(screen.getByRole('status')).toHaveTextContent('Tagging models failed')
    expect(screen.queryByRole('alert')).toBeNull()
    const calls = vi.mocked(fetchTagStatus).mock.calls.length
    await advance(3000)
    expect(vi.mocked(fetchTagStatus).mock.calls.length).toBe(calls)
    expect(screen.getByRole('status')).toHaveTextContent('')
  })
})
