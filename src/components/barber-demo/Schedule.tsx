import { BarberSection } from '@/components/barber-demo/BarberSection'
import { WhatsAppIcon } from '@/components/icons'
import { useBusiness } from '@/domain/business/BusinessContext'
import { businessWhatsAppLink } from '@/domain/business/format'

/**
 * Horarios, ubicación y contacto.
 *
 * Cuando el negocio no tiene dirección escrita publicada (`location.address` en
 * null), la ubicación se resuelve con su enlace de Google Maps en lugar de
 * inventar una calle. Un mapa embebido de Google exige clave de API, y no se
 * añade ninguna.
 */
export function Schedule() {
  const business = useBusiness()
  const rows = [
    { ...business.schedule.open, open: true },
    { ...business.schedule.closed, open: false },
  ]

  return (
    <BarberSection
      id="barberia-contacto"
      eyebrow="Ubicación"
      title="Visítanos"
      subtitle="Encuéntranos y agenda tu próxima cita."
    >
      <div className="grid gap-4 lg:grid-cols-2">
        <div className="barber-card p-6 sm:p-8">
          <h3 className="text-[11px] font-semibold uppercase tracking-[0.18em] text-[color:var(--bs-text-soft)]">
            🕐 Horarios
          </h3>

          <dl className="mt-6 divide-y divide-[color:var(--bs-line)]">
            {rows.map((row) => (
              <div key={row.days} className="flex items-center justify-between gap-4 py-4">
                <dt className="font-semibold">{row.days}</dt>
                <dd
                  className={
                    row.open
                      ? 'font-semibold tabular-nums text-[color:var(--brand-primary)]'
                      : 'text-[color:var(--bs-text-soft)]'
                  }
                >
                  {row.hours}
                </dd>
              </div>
            ))}
          </dl>

          <p className="mt-6 text-sm leading-relaxed text-[color:var(--bs-text-soft)]">
            {business.schedule.note}
          </p>
        </div>

        <div className="barber-card flex flex-col p-6 sm:p-8">
          <h3 className="text-[11px] font-semibold uppercase tracking-[0.18em] text-[color:var(--bs-text-soft)]">
            📍 Ubicación
          </h3>

          <p className="mt-6 text-lg font-bold tracking-tight">{business.legalName}</p>
          {/* Dirección escrita solo si el negocio la tiene publicada; si no, la nota. */}
          {business.location.address && (
            <p className="mt-2 text-sm text-[color:var(--bs-text-soft)]">
              {business.location.address}
            </p>
          )}
          <p className="mt-2 flex-1 text-sm leading-relaxed text-[color:var(--bs-text-soft)]">
            {business.location.note}
          </p>

          <div className="mt-7 flex flex-col gap-3 border-t border-[color:var(--bs-line)] pt-6 sm:flex-row">
            <a
              href={business.location.mapsUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="barber-btn w-full sm:w-auto"
            >
              <span aria-hidden="true">📍</span>
              Cómo llegar
            </a>
            <a
              href={businessWhatsAppLink(business)}
              target="_blank"
              rel="noopener noreferrer"
              className="barber-btn-ghost w-full sm:w-auto"
            >
              <WhatsAppIcon className="h-4 w-4" />
              WhatsApp
            </a>
          </div>

          <p className="mt-5 text-xs text-[color:var(--bs-text-soft)]">
            <a
              href={`tel:+${business.phone}`}
              className="transition hover:text-[color:var(--brand-primary)]"
            >
              📞 {business.phoneDisplay}
            </a>
          </p>
        </div>
      </div>
    </BarberSection>
  )
}
