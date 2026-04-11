import type { ChangeEvent } from 'react'
import FormField from './FormField'

interface PhoneInputProps {
  label: string
  name: string
  value: string
  onChange: (value: string) => void
  error?: string
  required?: boolean
  placeholder?: string
}

function formatPhone(raw: string): string {
  // Strip everything except digits
  let digits = raw.replace(/\D/g, '')

  // Replace leading 8 with 7
  if (digits.startsWith('8') && digits.length > 1) {
    digits = '7' + digits.slice(1)
  }

  // Ensure starts with 7
  if (digits.length > 0 && digits[0] !== '7') {
    digits = '7' + digits
  }

  // Limit to 11 digits
  digits = digits.slice(0, 11)

  if (digits.length === 0) return ''
  if (digits.length <= 1) return '+7'
  if (digits.length <= 4) return `+7 (${digits.slice(1)}`
  if (digits.length <= 7) return `+7 (${digits.slice(1, 4)}) ${digits.slice(4)}`
  if (digits.length <= 9) return `+7 (${digits.slice(1, 4)}) ${digits.slice(4, 7)}-${digits.slice(7)}`
  return `+7 (${digits.slice(1, 4)}) ${digits.slice(4, 7)}-${digits.slice(7, 9)}-${digits.slice(9)}`
}

export default function PhoneInput({ label, name, value, onChange, error, required, placeholder }: PhoneInputProps) {
  function handleChange(e: ChangeEvent<HTMLInputElement>) {
    const formatted = formatPhone(e.target.value)
    onChange(formatted)
  }

  return (
    <FormField
      label={label}
      name={name}
      value={value}
      onChange={handleChange}
      error={error}
      required={required}
      placeholder={placeholder || '+7 (___) ___-__-__'}
      type="tel"
    />
  )
}
