import { apiGet, apiPost, getApiKey, setApiKey, clearApiKey, subscribeApiKey } from './client'
import { vi, describe, it, expect, beforeEach, afterEach } from 'vitest'

describe('client', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.restoreAllMocks()
  })

  it('getApiKey/setApiKey use localStorage', () => {
    expect(getApiKey()).toBe('')
    setApiKey('my-key')
    expect(getApiKey()).toBe('my-key')
  })

  it('apiGet sends GET with headers', async () => {
    setApiKey('test-key')
    const mockFetch = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify({ ok: true }), { status: 200 }),
    )

    await apiGet('/test')

    expect(mockFetch).toHaveBeenCalledWith('/test', {
      headers: {
        'Content-Type': 'application/json',
        'X-API-Key': 'test-key',
      },
    })
  })

  it('apiPost sends body as JSON', async () => {
    const mockFetch = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify({ ok: true }), { status: 200 }),
    )

    await apiPost('/test', { foo: 'bar' })

    expect(mockFetch).toHaveBeenCalledWith('/test', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ foo: 'bar' }),
    })
  })

  it('401 triggers redirect', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response('Unauthorized', { status: 401 }),
    )

    const originalLocation = window.location
    Object.defineProperty(window, 'location', {
      value: { ...originalLocation, href: '/console/', pathname: '/console/' },
      writable: true,
    })

    await expect(apiGet('/test')).rejects.toThrow('401')
    expect(window.location.href).toBe('/auth/login')

    Object.defineProperty(window, 'location', { value: originalLocation, writable: true })
  })

  describe('401 handling', () => {
    let originalLocation: Location
    beforeEach(() => {
      originalLocation = window.location
      Object.defineProperty(window, 'location', {
        value: { ...originalLocation, href: '/console/', pathname: '/console/' },
        writable: true,
      })
    })
    afterEach(() => {
      Object.defineProperty(window, 'location', { value: originalLocation, writable: true })
    })

    it('rejected key is removed and does not navigate', async () => {
      setApiKey('test-key')
      vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response('Unauthorized', { status: 401 }))

      await expect(apiGet('/test')).rejects.toThrow('401')
      expect(window.location.href).toBe('/console/')
      expect(getApiKey()).toBe('')
    })

    it('keeps a key that replaced the sent one meanwhile', async () => {
      setApiKey('old-key')
      let answer: (r: Response) => void = () => {}
      vi.spyOn(globalThis, 'fetch').mockReturnValue(new Promise<Response>((resolve) => { answer = resolve }))

      const pending = apiGet('/test')
      setApiKey('new-key')
      answer(new Response('Unauthorized', { status: 401 }))

      await expect(pending).rejects.toThrow('401')
      expect(window.location.href).toBe('/console/')
      expect(localStorage.getItem('pipimink-api-key')).toBe('new-key')
    })

    it('without a stored key navigates to the sign-in page', async () => {
      vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response('Unauthorized', { status: 401 }))

      await expect(apiGet('/test')).rejects.toThrow('401')
      expect(window.location.href).toBe('/auth/login')
    })
  })

  it('subscribeApiKey notifies on set and clear and stops after unsubscribe', () => {
    const cb = vi.fn()
    const unsubscribe = subscribeApiKey(cb)
    setApiKey('k')
    clearApiKey()
    expect(cb).toHaveBeenCalledTimes(2)
    expect(getApiKey()).toBe('')
    unsubscribe()
    setApiKey('k2')
    expect(cb).toHaveBeenCalledTimes(2)
  })
})
