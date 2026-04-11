import type { InputHTMLAttributes, TextareaHTMLAttributes } from 'react'

interface BaseProps {
  label: string
  name: string
  error?: string
  required?: boolean
  hint?: string
}

type InputProps = BaseProps & {
  multiline?: false
} & Omit<InputHTMLAttributes<HTMLInputElement>, 'name'>

type TextareaProps = BaseProps & {
  multiline: true
} & Omit<TextareaHTMLAttributes<HTMLTextAreaElement>, 'name'>

type FormFieldProps = InputProps | TextareaProps

export default function FormField(props: FormFieldProps) {
  const { label, name, error, required, multiline, hint, ...rest } = props

  const baseClasses =
    'w-full rounded-lg border px-3 py-2 text-sm text-stone-900 placeholder:text-stone-400 focus:outline-none focus:ring-2 focus:ring-amber-500 focus:border-amber-500 transition-colors'
  const borderClass = error ? 'border-red-400' : 'border-stone-300'

  return (
    <div>
      <label htmlFor={name} className="block text-sm font-medium text-stone-700 mb-1">
        {label}
        {required && <span className="text-red-500 ml-0.5">*</span>}
      </label>

      {multiline ? (
        <textarea
          id={name}
          name={name}
          className={`${baseClasses} ${borderClass} min-h-[80px]`}
          {...(rest as TextareaHTMLAttributes<HTMLTextAreaElement>)}
        />
      ) : (
        <input
          id={name}
          name={name}
          className={`${baseClasses} ${borderClass}`}
          {...(rest as InputHTMLAttributes<HTMLInputElement>)}
        />
      )}

      {hint && !error && <p className="mt-1 text-xs text-stone-400">{hint}</p>}
      {error && <p className="mt-1 text-xs text-red-600">{error}</p>}
    </div>
  )
}
