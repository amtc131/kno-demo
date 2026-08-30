import { Badge } from '@/components/ui/Badge'
import { useBusiness } from '@/domain/business/BusinessContext'
import { formatMoney } from '@/domain/business/format'

function Row({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-start justify-between gap-4 py-3">
      <dt className="text-sm text-ink-muted">{label}</dt>
      <dd className="min-w-0 text-right text-sm font-semibold">{value}</dd>
    </div>
  )
}

/**
 * Datos del negocio que alimentan la página pública y al asistente.
 * En V1 se muestran en modo lectura: la edición llega más adelante.
 */
export function Settings() {
  const business = useBusiness()

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <section className="panel p-5">
          <h3 className="font-bold tracking-tight">Datos del negocio</h3>
          <dl className="mt-3 divide-y divide-line-soft">
            <Row label="Nombre" value={business.legalName} />
            {/* Identificador con el que KNO separa los datos de cada negocio. */}
            <Row label="Identificador" value={business.id} />
            <Row label="Página pública" value={`kno.mx/${business.slug}`} />
            <Row label="Teléfono" value={business.phoneDisplay} />
            <Row
              label="Ubicación"
              value={business.location.address ?? 'Enlace de Google Maps'}
            />
          </dl>
        </section>

        <section className="panel p-5">
          <h3 className="font-bold tracking-tight">Horarios</h3>
          <dl className="mt-3 divide-y divide-line-soft">
            <Row label={business.schedule.open.days} value={business.schedule.open.hours} />
            <Row label={business.schedule.closed.days} value={business.schedule.closed.hours} />
          </dl>
          <p className="mt-3 text-xs leading-relaxed text-ink-muted">
            El asistente usa estos horarios para responder. Cambiarlos aquí los cambia en toda la
            plataforma.
          </p>
        </section>
      </div>

      <section className="panel p-5">
        <h3 className="font-bold tracking-tight">Servicios y precios</h3>
        <ul className="mt-3 divide-y divide-line-soft">
          {business.services.map((service) => (
            <li key={service.id} className="flex items-center gap-3 py-3">
              <span aria-hidden="true" className="text-lg">
                {service.icon}
              </span>
              <span className="min-w-0 flex-1">
                <span className="block truncate text-sm font-semibold">{service.name}</span>
                <span className="block truncate text-xs text-ink-muted">{service.duration}</span>
              </span>
              <span className="font-bold tabular-nums">{formatMoney(service.price)}</span>
            </li>
          ))}
        </ul>
      </section>

      <section className="panel p-5">
        <div className="flex flex-wrap items-center gap-3">
          <h3 className="font-bold tracking-tight">Conexiones</h3>
          <Badge tone="accent">🔒 Próximamente</Badge>
        </div>
        <ul className="mt-4 space-y-2">
          {[
            { icon: '💬', name: 'WhatsApp', note: 'Depende de la disponibilidad de la plataforma' },
            { icon: '📘', name: 'Facebook', note: 'Publicación automática' },
            { icon: '📷', name: 'Instagram', note: 'Publicación automática' },
          ].map((item) => (
            <li
              key={item.name}
              className="flex items-center gap-3 rounded-xl border border-dashed border-line-strong bg-surface-soft px-4 py-3"
            >
              <span aria-hidden="true" className="text-lg opacity-60">
                {item.icon}
              </span>
              <span className="min-w-0 flex-1">
                <span className="block truncate text-sm font-semibold text-ink-soft">
                  {item.name}
                </span>
                <span className="block truncate text-xs text-ink-muted">{item.note}</span>
              </span>
              <span className="flex-shrink-0 text-xs font-semibold text-ink-muted">Sin conectar</span>
            </li>
          ))}
        </ul>
      </section>

      <p className="rounded-xl border border-warn-500/30 bg-warn-50 px-4 py-3 text-xs leading-relaxed text-warn-500">
        <strong>Demostración.</strong> Esta sección es de solo lectura: la edición de datos y las
        conexiones con redes sociales llegarán en próximas versiones.
      </p>
    </div>
  )
}
