import { useState } from 'react'
import { Button } from '@/components/Button'
import { barber } from '@/data/barberDemoData'
import { cn } from '@/lib/cn'

const links = [
  { label: 'Inicio', href: '#barberia-inicio' },
  { label: 'Servicios', href: '#barberia-servicios' },
  { label: 'Promociones', href: '#barberia-promociones' },
  { label: 'Galería', href: '#barberia-galeria' },
  { label: 'Horarios', href: '#barberia-horarios' },
  { label: 'Contacto', href: '#barberia-contacto' },
]

/**
 * Header de la página pública del negocio. Es parte de la maqueta: vive dentro
 * de la demo, no reemplaza al header de KNO.
 */
export function BarberHeader({ onBook }: { onBook: () => void }) {
  const [open, setOpen] = useState(false)

  return (
    <header className="sticky top-0 z-30 border-b border-line bg-surface/95 text-ink backdrop-blur">
      <div className="mx-auto flex h-16 w-full max-w-5xl items-center justify-between gap-4 px-4 sm:px-6">
        <a href="#barberia-inicio" className="flex items-center gap-2 rounded-lg font-extrabold tracking-tight">
          <span aria-hidden="true">{barber.logo}</span>
          <span className="truncate">{barber.name}</span>
        </a>

        <nav aria-label="Navegación de la barbería" className="hidden md:block">
          <ul className="flex items-center gap-1">
            {links.map((link) => (
              <li key={link.href}>
                <a
                  href={link.href}
                  className="rounded-lg px-3 py-2 text-sm font-medium text-ink-soft transition hover:bg-surface-sunken hover:text-ink"
                >
                  {link.label}
                </a>
              </li>
            ))}
          </ul>
        </nav>

        <div className="flex items-center gap-2">
          <Button onClick={onBook} className="hidden sm:inline-flex">
            Reservar cita
          </Button>
          <button
            type="button"
            onClick={() => setOpen((value) => !value)}
            aria-expanded={open}
            aria-controls="barberia-menu"
            aria-label={open ? 'Cerrar menú de la barbería' : 'Abrir menú de la barbería'}
            className="flex h-11 w-11 items-center justify-center rounded-xl border border-line-strong text-ink transition hover:bg-surface-sunken md:hidden"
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

      <div
        id="barberia-menu"
        className={cn('border-t border-line md:hidden', open ? 'block' : 'hidden')}
      >
        <ul className="mx-auto w-full max-w-5xl px-4 py-3 sm:px-6">
          {links.map((link) => (
            <li key={link.href}>
              <a
                href={link.href}
                onClick={() => setOpen(false)}
                className="flex min-h-[48px] items-center rounded-xl px-3 font-medium text-ink-soft transition hover:bg-surface-sunken hover:text-ink"
              >
                {link.label}
              </a>
            </li>
          ))}
          <li className="pt-2">
            <Button
              size="lg"
              onClick={() => {
                setOpen(false)
                onBook()
              }}
              className="w-full"
            >
              Reservar cita
            </Button>
          </li>
        </ul>
      </div>
    </header>
  )
}
