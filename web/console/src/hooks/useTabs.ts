import { useId, type KeyboardEvent } from 'react'

/**
 * WAI-ARIA tabs with automatic activation: arrow keys (wrapping), Home and End select and focus a tab.
 * `current` is `selected` while it is offered, else the first tab; render the panel content by `current`.
 */
export function useTabs<T extends string>(ids: readonly T[], selected: T, onSelect: (id: T) => void, label: string) {
  const prefix = useId()
  const current = ids.includes(selected) ? selected : (ids[0] as T)
  const tabId = (id: T) => `${prefix}-tab-${id}`
  const panelId = `${prefix}-panel`

  const onKeyDown = (e: KeyboardEvent) => {
    const i = ids.indexOf(current)
    const n = ids.length
    const target = { ArrowRight: (i + 1) % n, ArrowLeft: (i - 1 + n) % n, Home: 0, End: n - 1 }[e.key]
    if (target === undefined) return
    e.preventDefault()
    const next = ids[target] as T
    onSelect(next)
    document.getElementById(tabId(next))?.focus()
  }

  return {
    current,
    listProps: { role: 'tablist', 'aria-label': label, onKeyDown },
    tabProps: (id: T) => ({
      role: 'tab',
      id: tabId(id),
      'aria-selected': id === current,
      'aria-controls': id === current ? panelId : undefined,
      tabIndex: id === current ? 0 : -1,
      onClick: () => onSelect(id),
    }),
    panelProps: { role: 'tabpanel', id: panelId, 'aria-labelledby': tabId(current) },
  }
}
