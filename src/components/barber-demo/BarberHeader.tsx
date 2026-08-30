import { useState } from 'react'
import { useBusiness } from '@/domain/business/BusinessContext'
import { useScrolled } from '@/hooks/useScrolled'
import { cn } from '@/lib/cn'

const links = [
  { label: 'Inicio', href: '#barberia-inicio' },
  { label: 'Servicios', href: '#barberia-servicios' },
  { label: 'Trabajos', href: '#barberia-galeria' },
  { label: 'Productos', href: '#barberia-productos' },
  { label: 'Promociones', href: '#barberia-promociones' },
  { label: 'Contacto', href: '#barberia-contacto' },
]

/**
 * Header de la página pública del negocio. Es la marca del negocio, no la de
 * KNO: vive dentro de la página pública y no reemplaza al header de la landing.
 */
export function BarberHeader({ onBook }: { onBook: () => void }) {
  const business = useBusiness()
  const [open, setOpen] = useState(false)
  // Al bajar, el fondo se vuelve sólido para que el menú no se pierda sobre la foto.
  const scrolled = useScrolled(24)

  return (
    <header
      className={cn(
        'sticky top-0 z-30 border-b transition duration-300',
        scrolled || open
          ? 'border-[color:var(--bs-line)] bg-[color:var(--bs-scrim)] backdrop-blur'
          : 'border-transparent bg-transparent',
      )}
    >
      <div className="mx-auto flex h-16 w-full max-w-6xl items-center justify-between gap-4 px-4 sm:px-6 lg:h-20">
        <a
          href="#barberia-inicio"
          className="flex min-w-0 items-center gap-2.5"
          aria-label={`${business.legalName} — inicio`}
        >
          <span aria-hidden="true" className="text-lg">
            {business.logo}
          </span>
          <span className="barber-display truncate text-sm sm:text-base">{business.name}</span>
        </a>

        <nav aria-label={`Navegación de ${business.name}`} className="hidden lg:block">
          <ul className="flex items-center gap-1">
            {links.map((link) => (
              <li key={link.href}>
                <a
                  href={link.href}
                  className="rounded-lg px-3 py-2 text-[11px] font-semibold uppercase tracking-[0.14em] text-[color:var(--bs-text-soft)] transition hover:text-[color:var(--brand-primary)]"
                >
                  {link.label}
                </a>
              </li>
            ))}
          </ul>
        </nav>

        <div className="flex flex-shrink-0 items-center gap-2">
          <button type="button" onClick={onBook} className="barber-btn hidden text-xs sm:inline-flex">
            Reservar cita
          </button>

          <button
            type="button"
            onClick={() => setOpen((value) => !value)}
            aria-expanded={open}
            aria-controls="barberia-menu"
            aria-label={open ? 'Cerrar menú del negocio' : 'Abrir menú del negocio'}
            className="flex h-11 w-11 items-center justify-center rounded-xl border border-[color:var(--bs-line-strong)] transition hover:border-[color:var(--brand-primary)] lg:hidden"
          >
            <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" aria-hidden="true">
              <path
                d={open ? 'M6 6l12 12M18 6L6 18' : 'M4 7h16M4 12h16M4 17h16'}
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
              />
            </svg>
          </button>
        </div>
      </div>

      {/* Navegación móvil: el mismo menú, en vertical y con objetivos grandes. */}
      <div
        id="barberia-menu"
        className={cn(
          'border-t border-[color:var(--bs-line)] bg-[color:var(--bs-bg)] lg:hidden',
          open ? 'block' : 'hidden',
        )}
      >
        <ul className="mx-auto w-full max-w-6xl px-4 py-3 sm:px-6">
          {links.map((link) => (
            <li key={link.href}>
              <a
                href={link.href}
                onClick={() => setOpen(false)}
                className="flex min-h-[48px] items-center rounded-xl px-3 text-sm font-semibold uppercase tracking-[0.14em] text-[color:var(--bs-text-soft)] transition hover:bg-[color:var(--bs-surface-2)] hover:text-[color:var(--bs-text)]"
              >
                {link.label}
              </a>
            </li>
          ))}
          <li className="pt-2">
            <button
              type="button"
              onClick={() => {
                setOpen(false)
                onBook()
              }}
              className="barber-btn w-full"
            >
              Reservar cita
            </button>
          </li>
        </ul>
      </div>
    </header>
  )
}
