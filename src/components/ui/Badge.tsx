import type { ReactNode } from 'react'
import { cn } from '@/lib/cn'

export type BadgeTone = 'neutral' | 'brand' | 'accent' | 'success' | 'warning' | 'danger'

/**
 * Tonos discretos: fondo tintado a baja opacidad sobre la superficie oscura y
 * texto en el color. Nada saturado.
 */
const tones: Record<BadgeTone, string> = {
  neutral: 'border-line-strong bg-surface-sunken text-ink-soft',
  brand: 'border-brand-500/30 bg-brand-500/10 text-brand-500',
  accent: 'border-accent-500/30 bg-accent-500/10 text-accent-500',
  success: 'border-mint-500/30 bg-mint-500/10 text-mint-500',
  warning: 'border-warn-500/30 bg-warn-500/10 text-warn-500',
  danger: 'border-danger-500/30 bg-danger-500/10 text-danger-500',
}

interface BadgeProps {
  tone?: BadgeTone
  icon?: string
  className?: string
  children: ReactNode
}

/** Etiqueta de estado reutilizable (agenda, publicaciones, planes). */
export function Badge({ tone = 'neutral', icon, className, children }: BadgeProps) {
  return (
    <span className={cn('badge', tones[tone], className)}>
      {icon && (
        <span aria-hidden="true" className="text-xs">
          {icon}
        </span>
      )}
      {children}
    </span>
  )
}
