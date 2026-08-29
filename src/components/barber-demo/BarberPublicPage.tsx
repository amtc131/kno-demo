import { Button, LinkButton } from '@/components/Button'
import { WhatsAppIcon } from '@/components/icons'
import { BarberHeader } from '@/components/barber-demo/BarberHeader'
import { BarberHero } from '@/components/barber-demo/BarberHero'
import { Gallery } from '@/components/barber-demo/Gallery'
import { Promotions } from '@/components/barber-demo/Promotions'
import { Schedule } from '@/components/barber-demo/Schedule'
import { Services } from '@/components/barber-demo/Services'
import { barber } from '@/data/barberDemoData'

interface BarberPublicPageProps {
  onBook: (serviceId?: string) => void
}

const demoWhatsapp = `https://wa.me/${barber.phone}?text=${encodeURIComponent(
  'Hola, quiero agendar una cita en Barbería El Primo.',
)}`

/** Página pública del negocio: lo que verían los clientes de la barbería. */
export function BarberPublicPage({ onBook }: BarberPublicPageProps) {
  return (
    <div className="overflow-hidden rounded-2xl border border-line bg-surface-panel shadow-soft">
      {/* Barra de navegador para dejar claro que es una página web del negocio. */}
      <div className="flex items-center gap-2 border-b border-line bg-surface-soft px-4 py-3">
        <span className="h-2.5 w-2.5 rounded-full bg-danger-500/60" aria-hidden="true" />
        <span className="h-2.5 w-2.5 rounded-full bg-warn-500/60" aria-hidden="true" />
        <span className="h-2.5 w-2.5 rounded-full bg-mint-500/60" aria-hidden="true" />
        <span className="ml-2 truncate rounded-md bg-surface-panel px-2.5 py-1 text-[11px] text-ink-muted shadow-ring">
          barberiaelprimo.mx
        </span>
      </div>

      <BarberHeader onBook={() => onBook()} />
      <BarberHero onBook={() => onBook()} />
      <Services onBook={(serviceId) => onBook(serviceId)} />
      <Promotions />
      <Gallery />
      <Schedule />

      <section
        id="barberia-contacto"
        className="scroll-mt-20 border-t border-line bg-gradient-to-br from-brand-50 to-surface"
      >
        <div className="mx-auto w-full max-w-5xl px-4 py-12 text-center sm:px-6 sm:py-16">
          <h2 className="text-balance text-2xl font-extrabold tracking-tight sm:text-3xl">
            ¿Listo para tu próximo corte?
          </h2>
          <p className="mx-auto mt-3 max-w-md text-ink-soft">{barber.promo.text}</p>

          <div className="mt-7 flex flex-col justify-center gap-3 sm:flex-row">
            <Button size="lg" onClick={() => onBook()} className="w-full sm:w-auto">
              Reservar cita
            </Button>
            <LinkButton
              href={demoWhatsapp}
              external
              variant="whatsapp"
              size="lg"
              className="w-full sm:w-auto"
            >
              <WhatsAppIcon />
              WhatsApp
            </LinkButton>
          </div>
        </div>
      </section>
    </div>
  )
}
