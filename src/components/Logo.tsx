import { cn } from '@/lib/cn'

interface LogoProps {
  className?: string
}

/**
 * Marca KNO: un wordmark tipográfico, sin icono.
 * La última letra va en el color de acento como único gesto de identidad.
 */
export function Logo({ className }: LogoProps) {
  return (
    <span
      className={cn(
        'select-none font-extrabold uppercase leading-none tracking-[-0.04em] text-ink',
        className ?? 'text-xl',
      )}
    >
      KN<span className="text-brand-500">O</span>
    </span>
  )
}
