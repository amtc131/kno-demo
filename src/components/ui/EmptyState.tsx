import type { ReactNode } from 'react'
import { cn } from '@/lib/cn'

interface EmptyStateProps {
  icon?: string
  title: string
  description?: string
  action?: ReactNode
  className?: string
}

/** Estado vacío consistente para listas y paneles sin datos. */
export function EmptyState({ icon = '📭', title, description, action, className }: EmptyStateProps) {
  return (
    <div
      className={cn(
        'flex flex-col items-center justify-center rounded-xl border border-dashed border-line-strong bg-surface-soft px-6 py-10 text-center',
        className,
      )}
    >
      <span aria-hidden="true" className="text-2xl">
        {icon}
      </span>
      <p className="mt-3 font-semibold">{title}</p>
      {description && (
        <p className="mt-1 max-w-sm text-sm leading-relaxed text-ink-soft">{description}</p>
      )}
      {action && <div className="mt-4">{action}</div>}
    </div>
  )
}
