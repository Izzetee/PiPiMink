const API_KEY_STORAGE_KEY = 'pipimink-api-key'

export function getApiKey(): string {
  return localStorage.getItem(API_KEY_STORAGE_KEY) ?? ''
}

const API_KEY_EVENT = 'pipimink-api-key'

export function setApiKey(key: string): void {
  localStorage.setItem(API_KEY_STORAGE_KEY, key)
  window.dispatchEvent(new Event(API_KEY_EVENT))
}

export function clearApiKey(): void {
  localStorage.removeItem(API_KEY_STORAGE_KEY)
  window.dispatchEvent(new Event(API_KEY_EVENT))
}

// Store subscription for useSyncExternalStore: this tab (event) and other tabs (storage).
export function subscribeApiKey(cb: () => void): () => void {
  const onStorage = (e: StorageEvent) => {
    if (e.key === null || e.key === API_KEY_STORAGE_KEY) cb()
  }
  window.addEventListener(API_KEY_EVENT, cb)
  window.addEventListener('storage', onStorage)
  return () => {
    window.removeEventListener(API_KEY_EVENT, cb)
    window.removeEventListener('storage', onStorage)
  }
}

// Each request reads the key once; on 401 the response is judged against that sent key.
async function request(method: string, path: string, body?: unknown): Promise<Response> {
  const sentKey = getApiKey()
  const h: Record<string, string> = { 'Content-Type': 'application/json' }
  if (sentKey) h['X-API-Key'] = sentKey
  const res = await fetch(path, method === 'GET'
    ? { headers: h }
    : { method, headers: h, body: body !== undefined ? JSON.stringify(body) : undefined })
  if (!res.ok) {
    if (res.status === 401) {
      if (sentKey) {
        // A key saved meanwhile (this or another tab) was never rejected.
        if (getApiKey() === sentKey) clearApiKey()
      } else if (!window.location.pathname.startsWith('/auth/')) {
        window.location.href = '/auth/login'
      }
    }
    throw new Error(`${method} ${path}: ${res.status} ${res.statusText}`)
  }
  return res
}

export async function apiGet<T>(path: string): Promise<T> {
  return (await request('GET', path)).json() as Promise<T>
}

export async function apiPost<T>(path: string, body?: unknown): Promise<T> {
  return (await request('POST', path, body)).json() as Promise<T>
}

export async function apiPatch<T>(path: string, body: unknown): Promise<T> {
  return (await request('PATCH', path, body)).json() as Promise<T>
}

export async function apiPut<T>(path: string, body: unknown): Promise<T> {
  return (await request('PUT', path, body)).json() as Promise<T>
}

export async function apiDelete<T = unknown>(path: string, body?: unknown): Promise<T> {
  return (await request('DELETE', path, body)).json() as Promise<T>
}
