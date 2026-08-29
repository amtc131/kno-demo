import { Button, LinkButton } from '@/components/Button'
import { PhotoPlaceholder } from '@/components/PhotoPlaceholder'
import { barber } from '@/data/barberDemoData'

export function BarberHero({ onBook }: { onBook: () => void }) {
  return (
    <section
      id="barberia-inicio"
      className="scroll-mt-20 border-b border-line bg-gradient-to-br from-surface-panel via-surface-raised to-surface-sunken text-ink"
    >
      <div className="mx-auto grid w-full max-w-5xl items-center gap-8 px-4 py-12 sm:px-6 sm:py-16 lg:grid-cols-2 lg:gap-12 lg:py-20">
        <div>
          <p className="inline-flex items-center gap-2 rounded-full border border-line bg-surface-sunken px-3 py-1 text-xs font-semibold uppercase tracking-wide text-ink-soft">
            <span aria-hidden="true">⭐</span>
            {barber.rating} · {barber.reviews} reseñas
          </p>

          <h1 className="mt-5 text-balance text-3xl font-extrabold leading-[1.1] tracking-tight sm:text-4xl lg:text-5xl">
            {barber.heroTitle}
          </h1>

          <p className="mt-4 max-w-lg leading-relaxed text-ink-soft">{barber.heroSubtitle}</p>

          <div className="mt-8 flex flex-col gap-3 sm:flex-row">
            <Button size="lg" onClick={onBook} className="w-full sm:w-auto">
              Reservar cita
            </Button>
            <LinkButton
              href="#barberia-servicios"
              variant="secondary"
              size="lg"
              className="w-full border-line-strong bg-surface-sunken text-ink hover:border-line-strong hover:bg-surface-raised hover:text-ink sm:w-auto"
            >
              Ver servicios
            </LinkButton>
          </div>

          <dl className="mt-8 flex flex-wrap gap-x-8 gap-y-3 text-sm">
            <div>
              <dt className="text-ink-muted">Horario</dt>
              <dd className="font-semibold">{barber.schedule.weekdays.hours}</dd>
            </div>
            <div>
              <dt className="text-ink-muted">Ubicación</dt>
              <dd className="font-semibold">{barber.location.area}</dd>
            </div>
          </dl>
        </div>

        <PhotoPlaceholder
          label="Barbería El Primo"
          from="#111827"
          to="#57534e"
          icon="💈"
          className="aspect-[4/3] w-full ring-1 ring-white/15 lg:aspect-[5/4]"
        />
      </div>
    </section>
  )
}
