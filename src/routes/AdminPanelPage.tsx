import { useEffect } from 'react'
import { AdminGallery } from '@/components/admin/AdminGallery'
import { Button } from '@/components/Button'
import { Logo } from '@/components/Logo'
import { EmptyState } from '@/components/ui/EmptyState'
import { useAuth } from '@/domain/auth/AuthProvider'
import { hasMultipleBusinesses, pickActiveBusiness } from '@/domain/auth/activeBusiness'
import { Link, navigate } from '@/lib/router'
import { site } from '@/lib/site'

/**
 * Panel del negocio, para el dueño autenticado.
 *
 * No es el panel de la demostración (`/{slug}/panel`), que sigue funcionando con
 * datos de ejemplo: este trabaja contra la API real y solo muestra lo que la
 * sesión permite.
 */
export default function AdminPanelPage() {
  const { status, user, businesses, logout } = useAuth()

  useEffect(() => {
    const previous = document.title
    document.title = `Panel · ${site.name}`
    return () => {
      document.title = previous
    }
  }, [])

  // Sin sesión no hay panel que enseñar.
  useEffect(() => {
    if (status === 'unauthenticated') {
      navigate('/login', { replace: true })
    }
  }, [status])

  if (status !== 'authenticated') {
    return (
      <main
        role="status"
        aria-live="polite"
        className="flex min-h-screen items-center justify-center bg-surface px-4"
      >
        <p className="text-sm text-ink-soft">Cargando…</p>
      </main>
    )
  }

  const business = pickActiveBusiness(businesses)

  return (
    <div className="min-h-screen bg-surface">
      <header className="sticky top-0 z-40 border-b border-line bg-surface/90 backdrop-blur-md">
        <div className="mx-auto flex h-14 w-full max-w-5xl items-center gap-3 px-4 sm:px-6">
          <Link to="/" className="flex flex-shrink-0 items-center" ariaLabel={`Volver a ${site.name}`}>
            <Logo className="text-base" />
          </Link>

          <span aria-hidden="true" className="hidden h-5 w-px bg-line sm:block" />

          <p className="min-w-0 flex-1 truncate text-sm font-semibold">
            {business?.name ?? 'Sin negocio'}
          </p>

          <span className="hidden min-w-0 truncate text-xs text-ink-muted sm:inline">
            {user?.email}
          </span>

          <Button variant="ghost" onClick={() => void logout()} className="flex-shrink-0">
            Salir
          </Button>
        </div>
      </header>

      <main className="mx-auto w-full max-w-5xl px-4 py-6 sm:px-6 sm:py-8">
        {business === null ? (
          <EmptyState
            icon="🏪"
            title="Tu cuenta todavía no administra ningún negocio"
            description="Escríbenos y lo damos de alta para que puedas empezar a publicar."
          />
        ) : (
          <>
            {/*
              TEMPORAL: con varias membresías se usa la primera. Cuando exista
              el selector de negocios, este aviso desaparece con él.
            */}
            {hasMultipleBusinesses(businesses) && (
              <p className="mb-6 rounded-xl border border-warn-500/30 bg-warn-50 px-4 py-3 text-xs leading-relaxed text-warn-500">
                Administras varios negocios. Por ahora se muestra{' '}
                <strong>{business.name}</strong>; el selector llegará en una próxima versión.
              </p>
            )}

            <section>
              <header className="mb-5">
                <h1 className="text-xl font-extrabold tracking-tight sm:text-2xl">Trabajos</h1>
                <p className="mt-1 text-sm leading-relaxed text-ink-soft">
                  Lo que se ve en{' '}
                  <Link
                    to={`/${business.slug}`}
                    className="font-semibold text-brand-500 transition hover:text-brand-600"
                  >
                    tu página pública
                  </Link>
                  . Los borradores solo los ves tú.
                </p>
              </header>

              <AdminGallery businessId={business.id} />
            </section>
          </>
        )}
      </main>
    </div>
  )
}
