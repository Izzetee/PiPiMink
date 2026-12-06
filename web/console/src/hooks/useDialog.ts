import { useEffect, useRef, useState, type RefObject } from 'react'

const FOCUSABLE = 'button, a[href], input, select, textarea, [tabindex]:not([tabindex="-1"])'

function focusables(container: HTMLElement): HTMLElement[] {
  return [...container.querySelectorAll<HTMLElement>(FOCUSABLE)].filter((el) => !(el as HTMLButtonElement).disabled)
}

// Tab and Shift+Tab wrap inside `container`; focus that is outside it (or lost to the body) is brought back in.
export function wrapTab(container: HTMLElement, e: KeyboardEvent): void {
  if (e.key !== 'Tab') return
  const list = focusables(container)
  const first = list[0]
  const last = list[list.length - 1]
  if (!first || !last) return
  if (!container.contains(document.activeElement)) {
    e.preventDefault()
    ;(e.shiftKey ? last : first).focus()
  } else if (e.shiftKey && document.activeElement === first) {
    e.preventDefault()
    last.focus()
  } else if (!e.shiftKey && document.activeElement === last) {
    e.preventDefault()
    first.focus()
  }
}

// Remembers the focused element while rendering (before React's autoFocus moves it) and gives focus back on unmount:
// to that element, or to the page content when it is gone. Only when focus was lost (on the body): a replacement form
// that took focus already, or a StrictMode effect replay with the dialog still open, keeps it.
export function useReturnFocus(): void {
  const [opener] = useState(() => document.activeElement)
  useEffect(() => () => {
    if (document.activeElement && document.activeElement !== document.body) return
    const target = opener instanceof HTMLElement && opener !== document.body && opener.isConnected
      ? opener
      : document.querySelector<HTMLElement>('main')
    target?.focus()
  }, [opener])
}

// Modal dialog behaviour for a component that is mounted only while open: initial focus, Tab wrap, Escape, return focus.
export function useDialog(ref: RefObject<HTMLElement | null>, onClose: () => void): void {
  useReturnFocus()
  const onCloseRef = useRef(onClose)
  useEffect(() => { onCloseRef.current = onClose })

  useEffect(() => {
    const el = ref.current
    if (!el) return
    if (!el.contains(document.activeElement)) {
      ;(el.querySelector<HTMLElement>('[data-autofocus]') ?? focusables(el)[0])?.focus()
    }
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === 'Escape' && !e.defaultPrevented) {
        e.preventDefault()
        onCloseRef.current()
      } else if (el) {
        wrapTab(el, e)
      }
    }
    document.addEventListener('keydown', onKeyDown)
    return () => document.removeEventListener('keydown', onKeyDown)
  }, [ref])
}
