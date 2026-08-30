import { useEffect, useState, type ReactNode } from 'react'
import { Logo } from '@/components/Logo'
import { demoViews, type DemoView } from '@/components/barber-demo/DemoNav'
import { useBusiness } from '@/domain/business/BusinessContext'
import { Link } from '@/lib/router'
import { site } from '@/lib/site'
import { useLockBodyScroll } from '@/hooks/useLockBodyScroll'
import { cn } from '@/lib/cn'

interface AppShellProps {
  active: DemoView
  onChange: (view: DemoView) => void
  children: ReactNode
}

function NavItems({
  active,
  onSelect,
  compact,
}: {
  active: DemoView
  onSelect: (view: DemoView) => void
  compact?: boolean
}) {
  return (
    <ul className="space-y-0.5">
      {demoViews.map((view) => {
        const selected = view.id === active
        return (
          <li key={view.id}>
            <button
              type="button"
              onClick={() => onSelect(view.id)}
              aria-current={selected ? 'page' : undefined}
              className={cn(
                'group relative flex w-full items-center gap-3 rounded-lg px-3 text-sm font-medium transition duration-150',
                compact ? 'min-h-[48px]' : 'min-h-[40px]',
                selected
                  ? 'bg-surface-sunken text-ink'
                  : 'text-ink-soft hover:bg-surface-sunken hover:text-ink',
              )}
            >
              {/* Barra lateral que marca el elemento activo. */}
              <span
                aria-hidden="true"
                className={cn(
                  'absolute left-0 top-1/2 h-5 w-0.5 -translate-y-1/2 rounded-full transition',
                  selected ? 'bg-brand-500' : 'bg-transparent',
                )}
              />
              <span aria-hidden="true" className="text-base">
                {view.icon}
              </span>
              <span className="truncate">{view.label}</span>
            </button>
          </li>
        )
      })}
    </ul>
  )
}

/** Iniciales del negocio para el avatar de la barra superior. */
function initialsOf(name: string): string {
  return name
    .split(' ')
    .slice(0, 2)
    .map((word) => word[0] ?? '')
    .join('')
    .toUpperCase()
}

/**
 * Marco de aplicación del panel: barra superior + sidebar en escritorio,
 * y menú desplegable en móvil. Muestra el negocio que se está administrando.
 */
export function AppShell({ active, onChange, children }: AppShellProps) {
  const business = useBusiness()
  const initials = initialsOf(business.name)
  const [menuOpen, setMenuOpen] = useState(false)
  useLockBodyScroll(menuOpen)

  // El menú móvil se cierra al llegar al layout de escritorio.
  useEffect(() => {
    const media = window.matchMedia('(min-width: 1024px)')
    const onChangeMedia = () => media.matches && setMenuOpen(false)
    media.addEventListener('change', onChangeMedia)
    return () => media.removeEventListener('change', onChangeMedia)
  }, [])

  const select = (view: DemoView) => {
    setMenuOpen(false)
    onChange(view)
  }

  const current = demoViews.find((view) => view.id === active)

  return (
    <div className="min-h-screen bg-surface">
      {/* Barra superior */}
      <header className="sticky top-0 z-40 border-b border-line bg-surface/90 backdrop-blur-md">
        <div className="mx-auto flex h-14 w-full max-w-[1600px] items-center gap-3 px-4 sm:px-6">
          <button
            type="button"
            onClick={() => setMenuOpen((open) => !open)}
            aria-expanded={menuOpen}
            aria-controls="demo-menu"
            aria-label={menuOpen ? 'Cerrar menú' : 'Abrir menú'}
            className="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-lg border border-line text-ink transition hover:bg-surface-sunken lg:hidden"
          >
            <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" aria-hidden="true">
              <path
                d={menuOpen ? 'M6 6l12 12M18 6L6 18' : 'M4 7h16M4 12h16M4 17h16'}
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
              />
            </svg>
          </button>

          <Link to="/" className="flex flex-shrink-0 items-center gap-2" ariaLabel={`Volver a ${site.name}`}>
            <Logo className="text-base" />
          </Link>

          <span aria-hidden="true" className="hidden h-5 w-px bg-line sm:block" />

          <p className="min-w-0 flex-1 truncate text-sm font-semibold">{business.name}</p>

          <span className="hidden rounded-md border border-warn-500/30 bg-warn-50 px-2 py-1 text-[11px] font-semibold text-warn-500 sm:inline">
            Demostración
          </span>

          <button
            type="button"
            aria-label="Notificaciones"
            className="relative flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-lg text-ink-soft transition hover:bg-surface-sunken sm:h-10 sm:w-10"
          >
            <span aria-hidden="true" className="text-base">
              🔔
            </span>
            <span
              aria-hidden="true"
              className="absolute right-2 top-2 h-1.5 w-1.5 rounded-full bg-accent-500"
            />
          </button>

          <span className="flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-full bg-brand-500 text-xs font-bold text-surface">
            {initials}
          </span>
        </div>
      </header>

      <div className="mx-auto flex w-full max-w-[1600px]">
        {/* Sidebar de escritorio */}
        <aside className="sticky top-14 hidden h-[calc(100vh-3.5rem)] w-60 flex-shrink-0 border-r border-line bg-surface-sidebar px-3 py-5 lg:block">
          <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-wide text-ink-muted">
            Negocio
          </p>
          <nav aria-label="Secciones del panel">
            <NavItems active={active} onSelect={select} />
          </nav>

          <div className="mt-6 rounded-xl border border-line bg-surface-soft p-3">
            <p className="text-xs font-semibold">Plan Negocio</p>
            <p className="mt-1 text-[11px] leading-relaxed text-ink-muted">
              Agenda, clientes, asistente y publicaciones incluidos.
            </p>
          </div>
        </aside>

        {/* Menú móvil */}
        {menuOpen && (
          <>
            <div
              className="fixed inset-0 top-14 z-30 bg-black/60 lg:hidden"
              onClick={() => setMenuOpen(false)}
              aria-hidden="true"
            />
            <nav
              id="demo-menu"
              aria-label="Secciones del panel"
              className="animate-fade-up fixed inset-x-0 top-14 z-30 max-h-[70vh] overflow-y-auto border-b border-line bg-surface-sidebar px-3 py-4 lg:hidden"
            >
              <NavItems active={active} onSelect={select} compact />
            </nav>
          </>
        )}

        <main id="demo-contenido" className="min-w-0 flex-1">
          {/* Encabezado de la vista activa */}
          <div className="border-b border-line bg-surface-sidebar px-4 py-5 sm:px-6 sm:py-6">
            <p className="text-[11px] font-semibold uppercase tracking-wide text-ink-muted">
              {business.name}
            </p>
            <h1 className="mt-1 flex items-center gap-2 text-xl font-extrabold tracking-tight sm:text-2xl">
              <span aria-hidden="true">{current?.icon}</span>
              {current?.label}
            </h1>
          </div>

          <div className="px-4 py-6 sm:px-6 sm:py-8">{children}</div>
        </main>
      </div>
    </div>
  )
}
