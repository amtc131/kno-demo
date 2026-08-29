import { useCountUp } from '@/hooks/useCountUp'
import { cn } from '@/lib/cn'

interface KpiCardProps {
  icon: string
  label: string
  value: number
  prefix?: string
  hint?: string
  /** Anima el número al entrar en pantalla. */
  animate?: boolean
  className?: string
}

/** Tarjeta de métrica del dashboard: número grande, etiqueta discreta. */
export function KpiCard({
  icon,
  label,
  value,
  prefix = '',
  hint,
  animate = true,
  className,
}: KpiCardProps) {
  const current = useCountUp(value, animate)

  return (
    <div className={cn('panel p-4 transition duration-200 hover:border-line-strong sm:p-5', className)}>
      <div className="flex items-center gap-2">
        <span
          aria-hidden="true"
          className="flex h-7 w-7 items-center justify-center rounded-lg bg-surface-sunken text-sm"
        >
          {icon}
        </span>
        <p className="text-sm font-medium text-ink-soft">{label}</p>
      </div>

      <p className="mt-3 text-2xl font-extrabold tracking-tight tabular-nums sm:text-3xl">
        {prefix}
        {current.toLocaleString('es-MX')}
      </p>

      {hint && <p className="mt-0.5 text-xs text-ink-muted">{hint}</p>}
    </div>
  )
}
