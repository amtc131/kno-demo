import { useBusiness } from '@/domain/business/BusinessContext'
import { businessWhatsAppLink } from '@/domain/business/format'
import { Link } from '@/lib/router'
import { site } from '@/lib/site'

/**
 * Pie de la página del negocio.
 *
 * La marca principal es la del negocio; KNO aparece solo como una línea discreta
 * al final, que es justo lo que la demo quiere demostrar.
 */
export function BarberFooter() {
  const business = useBusiness()
  const connected = business.socialLinks.filter((link) => link.url)

  return (
    <footer className="border-t border-[color:var(--bs-line)]">
      <div className="mx-auto w-full max-w-6xl px-4 py-14 sm:px-6">
        <div className="grid gap-10 sm:grid-cols-2 lg:grid-cols-3">
          <div>
            <p className="barber-display flex items-center gap-2.5 text-lg">
              <span aria-hidden="true">{business.logo}</span>
              {business.name}
            </p>
            <p className="mt-3 max-w-xs text-sm leading-relaxed text-[color:var(--bs-text-soft)]">
              {business.description}
            </p>
          </div>

          <div>
            <h2 className="text-[11px] font-semibold uppercase tracking-[0.18em] text-[color:var(--bs-text-soft)]">
              Dónde estamos
            </h2>
            {/* Sin dirección escrita publicada, la referencia es Google Maps. */}
            <a
              href={business.location.mapsUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="mt-4 inline-flex min-h-[44px] items-center text-sm transition hover:text-[color:var(--brand-primary)]"
            >
              📍 Cómo llegar
            </a>
            <p className="mt-2 text-sm text-[color:var(--bs-text-soft)]">
              {business.schedule.open.days} · {business.schedule.open.hours}
            </p>
            <p className="mt-1 text-sm text-[color:var(--bs-text-soft)]">
              {business.schedule.closed.days} · {business.schedule.closed.hours}
            </p>
          </div>

          <div>
            <h2 className="text-[11px] font-semibold uppercase tracking-[0.18em] text-[color:var(--bs-text-soft)]">
              Contacto
            </h2>
            <ul className="mt-4 space-y-1">
              <li>
                <a
                  href={businessWhatsAppLink(business)}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex min-h-[44px] items-center text-sm transition hover:text-[color:var(--brand-primary)]"
                >
                  WhatsApp
                </a>
              </li>
              <li>
                <a
                  href={`tel:+${business.phone}`}
                  className="inline-flex min-h-[44px] items-center text-sm transition hover:text-[color:var(--brand-primary)]"
                >
                  {business.phoneDisplay}
                </a>
              </li>
              {/* Solo se enlazan las redes que ya tienen URL real del negocio. */}
              {connected.map((link) => (
                <li key={link.id}>
                  <a
                    href={link.url as string}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex min-h-[44px] items-center text-sm transition hover:text-[color:var(--brand-primary)]"
                  >
                    {link.label}
                  </a>
                </li>
              ))}
              <li>
                <a
                  href="#barberia-redes"
                  className="inline-flex min-h-[44px] items-center text-sm text-[color:var(--bs-text-soft)] transition hover:text-[color:var(--brand-primary)]"
                >
                  Redes sociales
                </a>
              </li>
            </ul>
          </div>
        </div>

        <div className="mt-12 flex flex-col gap-3 border-t border-[color:var(--bs-line)] pt-6 text-xs text-[color:var(--bs-text-soft)] sm:flex-row sm:items-center sm:justify-between">
          <p>
            © {site.year} {business.legalName}
          </p>
          <p>
            Powered by{' '}
            <Link to="/" className="font-semibold transition hover:text-[color:var(--brand-primary)]">
              {site.name}
            </Link>
          </p>
        </div>
      </div>
    </footer>
  )
}
