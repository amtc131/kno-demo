import { Logo } from '@/components/Logo'
import { WhatsAppIcon } from '@/components/icons'
import { barberDemoPath, footerLinks, site, whatsappLink } from '@/lib/site'
import { Link } from '@/lib/router'

export function Footer() {
  return (
    <footer className="border-t border-line bg-surface-soft">
      <div className="container-page py-12 sm:py-16">
        <div className="grid gap-10 md:grid-cols-[1.4fr_1fr_1fr]">
          <div>
            <div className="flex items-center gap-2.5">
              <Logo className="text-xl" />
            </div>
            <p className="mt-3 max-w-xs text-sm leading-relaxed text-ink-soft">
              {site.tagline} Ahorra tiempo atendiendo clientes y organizando tu negocio.
            </p>
            <a
              href={whatsappLink()}
              target="_blank"
              rel="noopener noreferrer"
              className="mt-5 inline-flex min-h-[44px] items-center gap-2 rounded-xl bg-mint-500 px-4 text-sm font-semibold text-surface transition hover:bg-mint-600"
            >
              <WhatsAppIcon />
              Hablar por WhatsApp
            </a>
          </div>

          <nav aria-label="Enlaces del sitio">
            <h2 className="text-sm font-bold uppercase tracking-wide text-ink-muted">Navegación</h2>
            <ul className="mt-4 space-y-1">
              {footerLinks.map((link) => (
                <li key={link.href}>
                  <Link
                    to={link.href}
                    className="inline-flex min-h-[44px] items-center rounded-lg text-sm text-ink-soft transition hover:text-brand-700"
                  >
                    {link.label}
                  </Link>
                </li>
              ))}
              <li>
                <Link
                  to={barberDemoPath}
                  className="inline-flex min-h-[44px] items-center rounded-lg text-sm font-semibold text-brand-700 transition hover:text-brand-800"
                >
                  Ver demo de barbería
                </Link>
              </li>
            </ul>
          </nav>

          <div>
            <h2 className="text-sm font-bold uppercase tracking-wide text-ink-muted">Contacto</h2>
            <ul className="mt-4 space-y-2 text-sm text-ink-soft">
              <li>
                <a
                  href={`mailto:${site.email}`}
                  className="transition hover:text-brand-700"
                >
                  {site.email}
                </a>
              </li>
              <li>Atención de lunes a sábado</li>
              <li>México</li>
            </ul>
          </div>
        </div>

        <div className="mt-10 flex flex-col gap-3 border-t border-line pt-6 text-xs text-ink-muted sm:flex-row sm:items-center sm:justify-between">
          <p>
            © {site.year} {site.name}. Todos los derechos reservados.
          </p>
          <p id="privacidad" className="max-w-lg sm:text-right">
            Sitio de demostración. Las funciones mostradas son ejemplos visuales y algunas
            integraciones dependen de la disponibilidad de cada plataforma.
          </p>
        </div>
      </div>
    </footer>
  )
}
