import { useEffect, useRef } from 'react'
import { getApiKey, subscribeApiKey } from '@/api/client'

// Calls `onRemoved` when the stored admin key is removed while the page is open (the server rejected it with 401, or
// another tab cleared it), so a page that has an API key prompt can offer a replacement without a reload.
export function useKeyRemoved(onRemoved: () => void): void {
  const cb = useRef(onRemoved)
  useEffect(() => { cb.current = onRemoved })
  useEffect(() => {
    let had = getApiKey() !== ''
    return subscribeApiKey(() => {
      const has = getApiKey() !== ''
      if (had && !has) cb.current()
      had = has
    })
  }, [])
}
