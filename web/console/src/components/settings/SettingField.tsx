import { useState, useId } from 'react'
import type { Setting, ProviderOption } from '@/types/settings'
import { Eye, EyeOff } from 'lucide-react'

interface SettingFieldProps {
  setting: Setting
  providerOptions?: ProviderOption[]
  /** Current value of the provider-select this model-select depends on */
  dependsOnValue?: string
  onChange?: (key: string, value: string | number | boolean) => void
  isModified?: boolean
}

export function SettingField({
  setting,
  providerOptions = [],
  dependsOnValue,
  onChange,
  isModified = false,
}: SettingFieldProps) {
  const [showSecret, setShowSecret] = useState(false)
  const labelId = useId()
  const fieldId = useId()
  const descriptionId = useId()
  // Props shared by every field type except the switch: description and required state.
  const fieldProps = {
    'aria-describedby': descriptionId,
    'aria-required': setting.required ? ('true' as const) : undefined,
  }

  const baseLabel = (
    <div className="flex items-center gap-2 mb-1.5">
      <label id={labelId} htmlFor={fieldId} className="text-sm font-medium text-slate-700 dark:text-slate-300">
        {setting.label}
        {setting.required && (
          <span aria-hidden="true" className="text-red-700 dark:text-red-400 ml-0.5">*</span>
        )}
      </label>
      {isModified && (
        <span className="inline-flex items-center px-1.5 py-0.5 text-[10px] font-semibold rounded bg-amber-100 dark:bg-amber-900/40 text-amber-700 dark:text-amber-400">
          Modified
        </span>
      )}
    </div>
  )

  const description = (
    <p id={descriptionId} className="mt-1 text-xs text-slate-500 dark:text-slate-400">
      {setting.description}
    </p>
  )

  const envKey = (
    <span className="mt-0.5 block text-[10px] font-mono text-slate-500 dark:text-slate-400">
      {setting.key}
    </span>
  )

  if (setting.type === 'toggle') {
    return (
      <div className="flex items-start justify-between gap-4 py-3">
        <div className="flex-1 min-w-0">
          {baseLabel}
          <p id={descriptionId} className="text-xs text-slate-500 dark:text-slate-400">
            {setting.description}
          </p>
          {envKey}
        </div>
        <button
          role="switch"
          aria-checked={Boolean(setting.value)}
          aria-labelledby={labelId}
          aria-describedby={descriptionId}
          onClick={() => onChange?.(setting.key, !setting.value)}
          className={`relative mt-0.5 inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ${
            setting.value
              ? 'bg-indigo-500 dark:bg-indigo-400'
              : 'bg-slate-500 dark:bg-slate-500'
          }`}
        >
          <span
            className={`pointer-events-none inline-block h-5 w-5 rounded-full bg-white shadow-sm ring-0 transition-transform duration-200 ${
              setting.value ? 'translate-x-5' : 'translate-x-0'
            }`}
          />
        </button>
      </div>
    )
  }

  // Native select: a value that is not among the options shows the placeholder option.
  const optionSelect = (options: { id: string; label: string }[], placeholder: string, disabled = false) => {
    const value = String(setting.value)
    return (
      <select
        {...fieldProps}
        id={fieldId}
        value={options.some((o) => o.id === value) ? value : ''}
        disabled={disabled}
        onChange={(e) => onChange?.(setting.key, e.target.value)}
        className="w-full max-w-sm px-3 py-2 text-sm rounded-lg border border-slate-500 dark:border-slate-400 bg-white dark:bg-slate-700 text-slate-800 dark:text-slate-200 disabled:cursor-not-allowed disabled:bg-slate-50 dark:disabled:bg-slate-800"
      >
        <option value="" disabled>
          {placeholder}
        </option>
        {options.map((o) => (
          <option key={o.id} value={o.id}>
            {o.label}
          </option>
        ))}
      </select>
    )
  }

  if (setting.type === 'provider-select') {
    return (
      <div className="py-3">
        {baseLabel}
        {optionSelect(providerOptions.map((p) => ({ id: p.id, label: p.name })), 'Select provider...')}
        {description}
        {envKey}
      </div>
    )
  }

  if (setting.type === 'model-select') {
    const provider = providerOptions.find((p) => p.id === dependsOnValue)
    const models = provider?.models ?? []
    return (
      <div className="py-3">
        {baseLabel}
        {optionSelect(models.map((m) => ({ id: m.id, label: m.name })), dependsOnValue ? 'Select model...' : 'Select a provider first', !dependsOnValue)}
        {description}
        {envKey}
      </div>
    )
  }

  if (setting.type === 'secret') {
    return (
      <div className="py-3">
        {baseLabel}
        <div className="relative">
          <input
            {...fieldProps}
            id={fieldId}
            type={showSecret ? 'text' : 'password'}
            value={String(setting.value)}
            onChange={(e) => onChange?.(setting.key, e.target.value)}
            className="w-full px-3 py-2 pr-10 text-sm font-mono rounded-lg border border-slate-500 dark:border-slate-400 bg-white dark:bg-slate-700 text-slate-800 dark:text-slate-200 focus:border-indigo-500 transition-colors"
          />
          <button
            onClick={() => setShowSecret(!showSecret)}
            aria-label={`Show ${setting.label}`}
            aria-pressed={showSecret}
            className="absolute right-1.5 p-1 top-1/2 -translate-y-1/2 text-slate-500 dark:text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition-colors"
          >
            {showSecret ? (
              <EyeOff className="w-4 h-4" strokeWidth={1.5} />
            ) : (
              <Eye className="w-4 h-4" strokeWidth={1.5} />
            )}
          </button>
        </div>
        {description}
        {envKey}
      </div>
    )
  }

  if (setting.type === 'number') {
    return (
      <div className="py-3">
        {baseLabel}
        <input
          {...fieldProps}
          id={fieldId}
          type="number"
          value={Number(setting.value)}
          min={setting.validation?.min}
          max={setting.validation?.max}
          step={setting.validation?.step}
          onChange={(e) => onChange?.(setting.key, Number(e.target.value))}
          className="w-full max-w-xs px-3 py-2 text-sm font-mono rounded-lg border border-slate-500 dark:border-slate-400 bg-white dark:bg-slate-700 text-slate-800 dark:text-slate-200 focus:border-indigo-500 transition-colors"
        />
        {description}
        {envKey}
      </div>
    )
  }

  // text, url, duration — all render as text inputs
  return (
    <div className="py-3">
      {baseLabel}
      <input
        {...fieldProps}
        id={fieldId}
        type="text"
        value={String(setting.value)}
        onChange={(e) => onChange?.(setting.key, e.target.value)}
        className={`w-full px-3 py-2 text-sm rounded-lg border border-slate-500 dark:border-slate-400 bg-white dark:bg-slate-700 text-slate-800 dark:text-slate-200 focus:border-indigo-500 transition-colors ${
          setting.type === 'duration' || setting.type === 'url'
            ? 'font-mono'
            : ''
        }`}
        placeholder={
          setting.type === 'duration'
            ? 'e.g., 30s, 2m, 1h'
            : setting.type === 'url'
              ? 'e.g., postgres://...'
              : ''
        }
      />
      {description}
      {envKey}
    </div>
  )
}
