import { WhatsAppIcon } from '@/components/icons'
import { useBusiness } from '@/domain/business/BusinessContext'
import { businessWhatsAppLink } from '@/domain/business/format'
import { Reveal } from '@/components/Section'

/** Cierre de la página: la duda se resuelve por WhatsApp, la visita se reserva. */
export function BarberContactCta({ onBook }: { onBook: () => void }) {
  const business = useBusiness()

  return (
    <section
      id="barberia-whatsapp"
      className="scroll-mt-20 border-t border-[color:var(--bs-line)] bg-[color:var(--bs-raised)]"
    >
      <div className="mx-auto w-full max-w-6xl px-4 py-16 text-center sm:px-6 sm:py-20 lg:py-24">
        <Reveal>
          <h2 className="barber-display text-balance text-3xl sm:text-4xl lg:text-5xl">
            ¿Tienes alguna duda?
          </h2>
          <p className="mx-auto mt-4 max-w-md leading-relaxed text-[color:var(--bs-text-soft)]">
            Escríbenos por WhatsApp y te decimos si hay lugar hoy mismo.
          </p>

          <div className="mx-auto mt-9 flex max-w-md flex-col justify-center gap-3 sm:max-w-none sm:flex-row">
            <a
              href={businessWhatsAppLink(business, `Hola, tengo una duda sobre ${business.name}.`)}
              target="_blank"
              rel="noopener noreferrer"
              className="barber-btn w-full sm:w-auto"
            >
              <WhatsAppIcon className="h-4 w-4" />
              Escríbenos por WhatsApp
            </a>
            <button type="button" onClick={onBook} className="barber-btn-ghost w-full sm:w-auto">
              Reservar cita
            </button>
          </div>
        </Reveal>
      </div>
    </section>
  )
}
