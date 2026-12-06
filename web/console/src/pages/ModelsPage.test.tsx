import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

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

import { fetchModels } from '@/api'
import { ModelsPage } from './ModelsPage'

describe('ModelsPage', () => {
  beforeEach(() => {
    vi.mocked(fetchModels).mockReset()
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
