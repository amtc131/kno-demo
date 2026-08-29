import { cn } from '@/lib/cn'

interface PhotoPlaceholderProps {
  label: string
  from: string
  to: string
  className?: string
  icon?: string
}

/**
 * Marcador de imagen para la demo. Se sustituye por fotos reales del cliente
 * cambiando este componente por un <img>.
 */
export function PhotoPlaceholder({ label, from, to, className, icon = '💈' }: PhotoPlaceholderProps) {
  return (
    <div
      className={cn('relative flex items-end overflow-hidden rounded-xl', className)}
      style={{ backgroundImage: `linear-gradient(135deg, ${from}, ${to})` }}
      role="img"
      aria-label={`Foto de ejemplo: ${label}`}
    >
      <span aria-hidden="true" className="absolute right-3 top-3 text-2xl opacity-70">
        {icon}
      </span>
      <span className="w-full bg-gradient-to-t from-black/55 to-transparent px-3 py-2 text-xs font-semibold text-ink">
        {label}
      </span>
    </div>
  )
}
