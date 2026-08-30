import { cn } from '@/lib/cn'

interface BarberFloatingCardProps {
  icon: string
  eyebrow: string
  title: string
  detail: string
  /**
   * Marca la tarjeta como ejemplo visual. Se usa cuando el contenido no sale de
   * datos reales del negocio: la página no debe hacer pasar por real algo que
   * todavía no lo es.
   */
  sample?: boolean
  /** Posicionamiento; en móvil las tarjetas fluyen y no se posicionan. */
  className?: string
}

/**
 * Tarjeta flotante del hero.
 *
 * Fondo oscuro translúcido con desenfoque y borde fino: da profundidad sobre la
 * fotografía sin robarle protagonismo. El posicionamiento lo decide quien la
 * usa, para que en móvil pueda fluir en una cuadrícula normal.
 */
export function BarberFloatingCard({
  icon,
  eyebrow,
  title,
  detail,
  sample = false,
  className,
}: BarberFloatingCardProps) {
  return (
    <div
      className={cn(
        'rounded-xl border border-[color:var(--bs-line-strong)] bg-[color:var(--bs-glass)] p-4',
        'shadow-[0_18px_40px_-24px_rgba(0,0,0,.95)] backdrop-blur-md',
        'animate-fade-up',
        className,
      )}
    >
      <p className="flex items-center gap-2 text-[10px] font-semibold uppercase tracking-[0.14em] text-[color:var(--bs-text-soft)]">
        <span aria-hidden="true" className="text-sm">
          {icon}
        </span>
        <span className="min-w-0">{eyebrow}</span>
        {sample && (
          <span className="ml-auto flex-shrink-0 rounded border border-[color:var(--bs-line-strong)] px-1.5 py-0.5 text-[9px] tracking-[0.12em]">
            Ejemplo
          </span>
        )}
      </p>

      <p className="mt-3 text-sm font-bold tracking-tight">{title}</p>
      <p className="mt-1 text-xs text-[color:var(--bs-text-soft)]">{detail}</p>
    </div>
  )
}
