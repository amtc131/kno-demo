import type { Testimonial } from '@/domain/business/types'
import { cn } from '@/lib/cn'

/**
 * Reseña de un cliente.
 *
 * El componente ya está listo para nombre, foto, comentario y calificación; hoy
 * no se pinta ninguna porque el negocio todavía no tiene reseñas publicadas y no
 * se inventan. Cuando `testimonials` traiga datos reales, esto los muestra.
 */
export function BarberTestimonialCard({ testimonial }: { testimonial: Testimonial }) {
  const { name, avatar, text, rating } = testimonial
  const initials = name
    .split(' ')
    .slice(0, 2)
    .map((part) => part[0] ?? '')
    .join('')
    .toUpperCase()

  return (
    <article className="barber-card flex h-full flex-col p-6">
      <p
        className="text-sm tracking-[0.2em] text-[color:var(--brand-primary)]"
        aria-label={`Calificación: ${rating} de 5`}
      >
        <span aria-hidden="true">{'★'.repeat(Math.max(0, Math.min(5, Math.round(rating))))}</span>
      </p>

      <p className="mt-4 flex-1 text-sm leading-relaxed text-[color:var(--bs-text-soft)]">{text}</p>

      <div className="mt-6 flex items-center gap-3 border-t border-[color:var(--bs-line)] pt-5">
        {avatar ? (
          <img
            src={avatar}
            alt=""
            loading="lazy"
            decoding="async"
            className="h-10 w-10 flex-shrink-0 rounded-full object-cover"
          />
        ) : (
          <span
            aria-hidden="true"
            className={cn(
              'flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-full',
              'bg-[color:var(--bs-surface-2)] text-xs font-bold',
            )}
          >
            {initials}
          </span>
        )}
        <p className="min-w-0 truncate text-sm font-semibold">{name}</p>
      </div>
    </article>
  )
}
