import { BarberSection } from '@/components/barber-demo/BarberSection'
import { BarberTestimonialCard } from '@/components/barber-demo/BarberTestimonialCard'
import { useBusiness } from '@/domain/business/BusinessContext'

/**
 * Reseñas de clientes.
 *
 * La página de reservas del negocio todavía no tiene reseñas publicadas, así que
 * no se muestra ningún nombre ni comentario inventado: solo el estado preparado.
 * Con `testimonials` lleno, las tarjetas se pintan sin tocar nada más.
 */
export function Testimonials() {
  const { testimonials } = useBusiness()

  return (
    <BarberSection
      id="barberia-resenas"
      eyebrow="Clientes"
      title="Reseñas"
      subtitle={
        testimonials.length > 0
          ? 'Lo que dicen quienes ya pasaron por la silla.'
          : 'Todavía no hay reseñas publicadas del negocio.'
      }
      tone="raised"
    >
      {testimonials.length === 0 ? (
        <div className="barber-card flex flex-col items-start gap-3 border-dashed p-8 sm:flex-row sm:items-center sm:gap-5">
          <span
            aria-hidden="true"
            className="flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-xl bg-[color:var(--bs-surface-2)] text-2xl"
          >
            ★
          </span>
          <div className="min-w-0">
            <p className="barber-display text-lg">Próximamente</p>
            <p className="mt-1.5 text-sm leading-relaxed text-[color:var(--bs-text-soft)]">
              Aquí aparecerán las reseñas reales de los clientes del negocio.
            </p>
          </div>
        </div>
      ) : (
        <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {testimonials.map((testimonial) => (
            <li key={testimonial.id}>
              <BarberTestimonialCard testimonial={testimonial} />
            </li>
          ))}
        </ul>
      )}
    </BarberSection>
  )
}
