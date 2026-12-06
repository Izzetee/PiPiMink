import { useId, useState } from 'react'
import { Key } from 'lucide-react'

interface AdminRequiredProps {
  userName: string
  canUseKey: boolean
  keyRejected?: boolean
  onUseKey: (key: string) => void
}

export function AdminRequired({ userName, canUseKey, keyRejected = false, onUseKey }: AdminRequiredProps) {
  const [value, setValue] = useState('')
  const inputId = useId()
  const rejectedId = useId()

  function submit(e: React.FormEvent) {
    e.preventDefault()
    const key = value.trim()
    if (key) onUseKey(key)
  }

  return (
    <div className="mx-5 mt-5 lg:mx-6 lg:mt-6 rounded-xl border border-amber-200 bg-amber-50/60 dark:border-amber-500/20 dark:bg-amber-950/30 px-4 py-3">
      <div className="flex items-start gap-3">
        <Key className="w-4 h-4 text-amber-700 dark:text-amber-400 mt-0.5 shrink-0" strokeWidth={1.75} aria-hidden="true" />
        <div className="flex-1">
          <h1 className="text-sm font-medium text-amber-800 dark:text-amber-300">Admin access required</h1>
          <p className="text-xs text-amber-700 dark:text-amber-400 mt-0.5 mb-2">
            You are signed in as {userName}. This page needs an administrator.
          </p>
          {/* The live region stays mounted so the text, added after a rejection, is announced. */}
          <p id={rejectedId} role="alert" className="text-xs font-medium text-red-700 dark:text-red-300 mb-2 empty:hidden">
            {keyRejected ? 'Key rejected (401)' : ''}
          </p>
          {canUseKey && (
            <form onSubmit={submit}>
              <label htmlFor={inputId} className="block text-xs font-medium text-amber-800 dark:text-amber-300 mb-1">
                Admin API key
              </label>
              <div className="flex gap-2">
                <input
                  id={inputId}
                  type="password"
                  autoComplete="off"
                  required
                  aria-describedby={keyRejected ? rejectedId : undefined}
                  value={value}
                  onChange={(e) => setValue(e.target.value)}
                  className="flex-1 max-w-xs px-3 py-1.5 text-sm rounded-lg border border-slate-500 bg-white dark:border-slate-400 dark:bg-slate-800 dark:text-slate-200"
                />
                <button
                  type="submit"
                  className="px-3 py-1.5 text-sm font-medium rounded-lg bg-amber-700 text-white hover:bg-amber-800 dark:bg-amber-700 dark:hover:bg-amber-800 transition-colors"
                >
                  Use key
                </button>
              </div>
            </form>
          )}
        </div>
      </div>
    </div>
  )
}
