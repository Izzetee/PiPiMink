import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, it, expect, vi } from 'vitest'
import { RoutingDecisionsList } from './RoutingDecisionsList'
import type { RoutingDecision } from '@/types/analytics'

const decision = (id: string, promptSnippet: string): RoutingDecision => ({
  id, timestamp: '2026-01-01T10:00:00Z', promptSnippet, fullPrompt: promptSnippet, analyzedTags: [], tagRelevance: {},
  selectedModel: 'gpt-x', provider: 'openai', routingReason: 'fits', evaluatorModel: 'router', evaluationTimeMs: 10,
  cacheHit: false, latencyMs: 100, status: 'success',
})

// jsdom has no matchMedia; the list reads the 640 px breakpoint when a decision is chosen.
function stubWidth(wide: boolean) {
  vi.stubGlobal('matchMedia', (media: string) => ({ matches: wide, media, addEventListener: () => {}, removeEventListener: () => {} }))
}

afterEach(() => vi.unstubAllGlobals())

const row = (name: RegExp) => screen.getByRole('button', { name })

function setup() {
  render(<RoutingDecisionsList decisions={[decision('d1', 'First prompt'), decision('d2', 'Second prompt')]} />)
  return userEvent.setup()
}

describe('RoutingDecisionsList', () => {
  it('Routing decision rows', async () => {
    stubWidth(true)
    const user = setup()
    await user.click(row(/First prompt/))
    expect(row(/First prompt/)).toHaveAttribute('aria-pressed', 'true')
    expect(row(/Second prompt/)).toHaveAttribute('aria-pressed', 'false')
  })

  it('Detail focus below 640 px', async () => {
    stubWidth(false)
    const user = setup()
    await user.click(row(/First prompt/))
    expect(screen.getByRole('heading', { name: 'Decision Detail' })).toHaveFocus()
    await user.click(screen.getByRole('button', { name: 'Close detail' }))
    expect(row(/First prompt/)).toHaveFocus()
  })

  it('Detail focus from 640 px', async () => {
    stubWidth(true)
    const user = setup()
    await user.click(row(/First prompt/))
    expect(row(/First prompt/)).toHaveFocus()
    await user.click(screen.getByRole('button', { name: 'Close detail' }))
    expect(row(/First prompt/)).toHaveFocus()
  })
})
