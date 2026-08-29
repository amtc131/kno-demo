import { useEffect, useState } from 'react'
import { Button, LinkButton } from '@/components/Button'
import { Logo } from '@/components/Logo'
import { barberDemoPath, navLinks, site } from '@/lib/site'
import { Link } from '@/lib/router'
import { requestDemo } from '@/lib/demoRequest'
import { useScrolled } from '@/hooks/useScrolled'
import { useLockBodyScroll } from '@/hooks/useLockBodyScroll'
import { cn } from '@/lib/cn'

export function Header() {
  const [menuOpen, setMenuOpen] = useState(false)
  const scrolled = useScrolled()
  useLockBodyScroll(menuOpen)

  // El menú móvil se cierra si la pantalla crece hasta el layout de escritorio.
  useEffect(() => {
    const media = window.matchMedia('(min-width: 1024px)')
    const onChange = () => media.matches && setMenuOpen(false)
    media.addEventListener('change', onChange)
    return () => media.removeEventListener('change', onChange)
  }, [])

  const handleDemo = () => {
    setMenuOpen(false)
    requestDemo()
  }

  return (
    <header
      className={cn(
        'fixed inset-x-0 top-0 z-50 transition duration-300',
        scrolled || menuOpen
          ? 'border-b border-line bg-surface/90 backdrop-blur-md'
          : 'border-b border-transparent bg-surface/70 backdrop-blur-sm',
      )}
    >
      <div className="container-page">
        <div className="flex h-16 items-center justify-between gap-4 lg:h-20">
          <a
            href="#inicio"
            className="flex items-center gap-2.5 rounded-lg"
            aria-label={`${site.name} — ir al inicio`}
          >
            <Logo className="text-xl" />
          </a>

          <nav aria-label="Navegación principal" className="hidden lg:block">
            <ul className="flex items-center gap-1">
              {navLinks.map((link) => (
                <li key={link.href}>
                  <a
                    href={link.href}
                    className="rounded-lg px-3 py-2 text-sm font-medium text-ink-soft transition hover:bg-brand-50 hover:text-brand-700"
                  >
                    {link.label}
                  </a>
                </li>
              ))}
              <li>
                <Link
                  to={barberDemoPath}
                  className="inline-flex items-center gap-1.5 rounded-lg px-3 py-2 text-sm font-semibold text-brand-700 transition hover:bg-brand-50"
                >
                  Ver demo
                  <span aria-hidden="true">→</span>
                </Link>
              </li>
            </ul>
          </nav>

          <div className="hidden lg:block">
            <Button onClick={handleDemo}>Solicitar demostración</Button>
          </div>

          <button
            type="button"
            onClick={() => setMenuOpen((open) => !open)}
            aria-expanded={menuOpen}
            aria-controls="menu-movil"
            aria-label={menuOpen ? 'Cerrar menú' : 'Abrir menú'}
            className="flex h-11 w-11 items-center justify-center rounded-xl border border-line-strong text-ink transition hover:bg-surface-soft lg:hidden"
          >
            <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" aria-hidden="true">
              {menuOpen ? (
                <path d="M6 6l12 12M18 6L6 18" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
              ) : (
                <path d="M4 7h16M4 12h16M4 17h16" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
              )}
            </svg>
          </button>
        </div>
      </div>

      {menuOpen && (
        <div
          id="menu-movil"
          className="animate-fade-up max-h-[calc(100dvh-4rem)] overflow-y-auto overscroll-contain border-t border-line bg-surface-panel lg:hidden"
        >
          <nav aria-label="Navegación móvil" className="container-page py-4">
            <ul className="flex flex-col gap-1">
              {navLinks.map((link) => (
                <li key={link.href}>
                  <a
                    href={link.href}
                    onClick={() => setMenuOpen(false)}
                    className="flex min-h-[48px] items-center rounded-xl px-3 text-base font-medium text-ink transition hover:bg-brand-50 hover:text-brand-700"
                  >
                    {link.label}
                  </a>
                </li>
              ))}
            </ul>
            <div className="mt-4 flex flex-col gap-3 border-t border-line pt-4">
              <Link
                to={barberDemoPath}
                onClick={() => setMenuOpen(false)}
                className="inline-flex min-h-[52px] items-center justify-center gap-2 rounded-xl border border-brand-200 bg-brand-50 px-6 text-base font-semibold text-brand-700 transition hover:bg-brand-100"
              >
                Ver demo de barbería
                <span aria-hidden="true">→</span>
              </Link>
              <Button size="lg" onClick={handleDemo}>
                Solicitar demostración
              </Button>
              <LinkButton
                href="#contacto"
                variant="secondary"
                size="lg"
                onClick={() => setMenuOpen(false)}
              >
                Contacto
              </LinkButton>
            </div>
          </nav>
        </div>
      )}
    </header>
  )
}
