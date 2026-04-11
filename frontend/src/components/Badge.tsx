import type { ReactNode } from 'react'

interface BadgeProps {
  variant: 'green' | 'amber' | 'red' | 'gray' | 'blue' | 'purple'
  children: ReactNode
}

const variantClasses: Record<BadgeProps['variant'], string> = {
  green: 'bg-green-100 text-green-800',
  amber: 'bg-amber-100 text-amber-800',
  red: 'bg-red-100 text-red-800',
  gray: 'bg-stone-100 text-stone-600',
  blue: 'bg-blue-100 text-blue-800',
  purple: 'bg-purple-100 text-purple-800',
}

export default function Badge({ variant, children }: BadgeProps) {
  return (
    <span
      className={`inline-flex items-center justify-center min-w-[5rem] px-2.5 py-0.5 rounded-full text-xs font-medium ${variantClasses[variant]}`}
    >
      {children}
    </span>
  )
}
