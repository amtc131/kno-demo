import { LinkButton } from '@/components/Button'
import { WhatsAppIcon } from '@/components/icons'
import { PhotoPlaceholder } from '@/components/PhotoPlaceholder'
import { Reveal, Section, SectionHeader } from '@/components/Section'
import { barberShop } from '@/data/demo'
import { barberDemoPath, whatsappLink } from '@/lib/site'
import { Link } from '@/lib/router'

/**
 * Mini sitio de un negocio ficticio. Sirve para que el cliente vea
 * exactamente cómo se vería su propia página dentro del servicio.
 */
export function BarberDemo() {
  const demoWhatsapp = whatsappLink(
    'Hola, vi la página de Barbería El Primo y me gustaría una demostración para mi negocio.',
  )

  return (
    <Section id="ejemplo" tone="soft">
      <SectionHeader
        eyebrow="Ejemplo real"
        title="Mira cómo funcionaría para una barbería."
        subtitle="Así se ve el nivel Presencia funcionando en un negocio. La barbería es el primer caso con el que estamos validando KNO; tu página llevaría tus servicios, tus precios y tus fotos."
      />

      <Reveal className="mt-12">
        <div className="card overflow-hidden shadow-lift">
          {/* Barra del navegador: enmarca la demo como un sitio real. */}
          <div className="flex items-center gap-2 border-b border-line bg-surface-soft px-4 py-3">
            <span className="h-2.5 w-2.5 rounded-full bg-danger-500/60" aria-hidden="true" />
            <span className="h-2.5 w-2.5 rounded-full bg-warn-500/60" aria-hidden="true" />
            <span className="h-2.5 w-2.5 rounded-full bg-mint-500/60" aria-hidden="true" />
            <span className="ml-2 truncate rounded-md bg-surface-panel px-2.5 py-1 text-[11px] text-ink-muted shadow-ring">
              barberiaelprimo.mx
            </span>
          </div>

          <div className="bg-surface-panel">
            {/* Portada del negocio */}
            <div className="relative overflow-hidden bg-gradient-to-br from-surface-panel to-surface-raised px-5 py-10 text-ink sm:px-8 sm:py-14">
              <p className="text-xs font-semibold uppercase tracking-widest text-ink-muted">
                Barbería
              </p>
              <h3 className="mt-2 text-3xl font-extrabold tracking-tight sm:text-4xl">
                {barberShop.name}
              </h3>
              <p className="mt-2 max-w-md text-sm text-ink-soft sm:text-base">{barberShop.claim}</p>

              <div className="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2 text-sm text-ink-soft">
                <span className="flex items-center gap-1.5">
                  <span aria-hidden="true">⭐</span>
                  <span className="font-semibold text-ink">{barberShop.rating}</span>
                  <span className="text-ink-muted">({barberShop.reviews} reseñas)</span>
                </span>
                <span className="flex items-center gap-1.5">
                  <span aria-hidden="true">📍</span>
                  {barberShop.address}
                </span>
              </div>

              <div className="mt-7 flex flex-col gap-3 sm:flex-row">
                <LinkButton href="#contacto" size="lg" className="w-full sm:w-auto">
                  Reservar cita
                </LinkButton>
                <LinkButton
                  href={demoWhatsapp}
                  external
                  variant="whatsapp"
                  size="lg"
                  className="w-full sm:w-auto"
                >
                  <WhatsAppIcon />
                  Enviar WhatsApp
                </LinkButton>
              </div>
            </div>

            <div className="grid gap-6 p-5 sm:p-8 lg:grid-cols-3">
              {/* Servicios y precios */}
              <div className="lg:col-span-2">
                <h4 className="text-lg font-bold tracking-tight">Servicios</h4>
                <ul className="mt-3 divide-y divide-line rounded-xl border border-line">
                  {barberShop.services.map((service) => (
                    <li
                      key={service.name}
                      className="flex items-center gap-3 px-4 py-3.5 transition hover:bg-surface-soft"
                    >
                      <span aria-hidden="true" className="text-lg">
                        {service.icon}
                      </span>
                      <span className="min-w-0 flex-1 truncate font-medium">{service.name}</span>
                      <span className="font-bold tabular-nums">{service.price}</span>
                    </li>
                  ))}
                </ul>

                <h4 className="mt-8 text-lg font-bold tracking-tight">Nuestro trabajo</h4>
                <div className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-4">
                  {barberShop.gallery.map((photo) => (
                    <PhotoPlaceholder
                      key={photo.label}
                      label={photo.label}
                      from={photo.from}
                      to={photo.to}
                      className="aspect-square w-full"
                      icon="✂️"
                    />
                  ))}
                </div>
              </div>

              {/* Horarios, ubicación y promoción */}
              <aside className="space-y-4">
                <div className="rounded-xl border border-line p-4">
                  <h4 className="text-sm font-bold uppercase tracking-wide text-ink-muted">
                    Horarios
                  </h4>
                  <p className="mt-2 font-semibold">{barberShop.schedule.days}</p>
                  <p className="text-ink-soft">{barberShop.schedule.hours}</p>
                  <p className="mt-2 inline-flex items-center gap-1.5 rounded-full bg-mint-50 px-2.5 py-1 text-xs font-semibold text-mint-700">
                    <span className="h-1.5 w-1.5 rounded-full bg-mint-500" aria-hidden="true" />
                    Abierto ahora
                  </p>
                </div>

                <div className="rounded-xl border border-line p-4">
                  <h4 className="text-sm font-bold uppercase tracking-wide text-ink-muted">
                    Ubicación
                  </h4>
                  <p className="mt-2 text-sm text-ink-soft">{barberShop.address}</p>
                  {/* Mapa ilustrativo: la versión final integra el mapa real del negocio. */}
                  <div
                    className="mt-3 flex h-28 items-center justify-center rounded-lg bg-surface-sunken text-2xl"
                    role="img"
                    aria-label="Mapa de ejemplo de la ubicación del negocio"
                  >
                    <span aria-hidden="true">🗺️</span>
                  </div>
                </div>

                <div className="rounded-xl border border-brand-200 bg-brand-50 p-4">
                  <h4 className="text-sm font-bold text-brand-900">{barberShop.promo.title}</h4>
                  <p className="mt-1 text-sm leading-relaxed text-brand-900/80">
                    {barberShop.promo.text}
                  </p>
                </div>
              </aside>
            </div>
          </div>
        </div>
      </Reveal>

      <Reveal className="mt-8 flex flex-col items-center gap-3">
        <Link
          to={barberDemoPath}
          className="inline-flex min-h-[52px] w-full items-center justify-center gap-2 rounded-xl bg-brand-500 px-6 text-base font-semibold text-surface shadow-soft transition hover:bg-brand-600 hover:shadow-lift sm:w-auto"
        >
          Ver demo
          <span aria-hidden="true">→</span>
        </Link>
        <p className="max-w-2xl text-center text-sm text-ink-muted">
          Negocio de ejemplo. Recorre la demo interactiva: página, asistente, publicaciones y panel.
        </p>
      </Reveal>
    </Section>
  )
}
