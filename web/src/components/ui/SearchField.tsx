import { useRef } from 'react'
import type { ChangeEvent } from 'react'

import { Icon } from '../Icon'

/** Pill search input with a lucide magnifier. */
export function SearchField({
  value,
  onChange,
  placeholder,
  label,
  onClear,
  autoFocus = false,
}: {
  value: string
  onChange: (event: ChangeEvent<HTMLInputElement>) => void
  placeholder: string
  label: string
  onClear?: () => void
  autoFocus?: boolean
}) {
  const inputRef = useRef<HTMLInputElement>(null)
  return (
    <div className="search-field">
      <Icon name="search" size={18} className="search-field-icon" />
      <input
        ref={inputRef}
        type="search"
        className="search-field-input"
        value={value}
        onChange={onChange}
        placeholder={placeholder}
        aria-label={label}
        autoFocus={autoFocus}
      />
      {value && onClear ? (
        <button
          type="button"
          className="search-field-clear"
          aria-label={label}
          onClick={() => {
            onClear()
            inputRef.current?.focus()
          }}
        >
          <Icon name="close" size={14} />
        </button>
      ) : null}
    </div>
  )
}
