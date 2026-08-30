import BusinessDashboardPage from '@/routes/BusinessDashboardPage'
import BusinessPublicPage from '@/routes/BusinessPublicPage'
import { useResolvedBusiness } from '@/domain/business/useResolvedBusiness'
import { Link } from '@/lib/router'
import { site } from '@/lib/site'

/**
 * Estado de pantalla completa mientras se resuelve el negocio.
 *
 * Deliberadamente sobrio: usa los mismos tokens que el resto de KNO y no
 * introduce diseño nuevo. Lo único que importa es que nunca se quede en blanco.
 */
function FullScreenState({
  icon,
  title,
  description,
  action,
}: {
  icon: string
  title: string
  description: string
  action?: React.ReactNode
}) {
  return (
    <main className="flex min-h-screen items-center justify-center bg-surface px-4">
      <div className="w-full max-w-md text-center">
        <span aria-hidden="true" className="text-4xl">
          {icon}
        </span>
        <h1 className="mt-5 text-xl font-extrabold tracking-tight">{title}</h1>
        <p className="mt-2 text-sm leading-relaxed text-ink-soft">{description}</p>
        {action && <div className="mt-7 flex justify-center gap-3">{action}</div>}
      </div>
    </main>
  )
}

const homeLinkClass =
  'inline-flex min-h-[44px] items-center justify-center rounded-xl border border-line ' +
  'bg-surface-panel px-4 text-sm font-semibold transition hover:border-line-strong hover:bg-surface-soft'

function Loading() {
  return (
    <main
      role="status"
      aria-live="polite"
      className="flex min-h-screen items-center justify-center bg-surface px-4"
    >
      <p className="text-sm text-ink-soft">Cargando negocio…</p>
    </main>
  )
}

function NotFound({ slug }: { slug: string }) {
  return (
    <FullScreenState
      icon="🔍"
      title="Negocio no encontrado"
      description={
        slug
          ? `No existe ningún negocio en ${site.name} con la dirección «${slug}».`
          : `Esa dirección no corresponde a ningún negocio en ${site.name}.`
      }
      action={
        <Link to="/" className={homeLinkClass}>
          Ir a {site.name}
        </Link>
      }
    />
  )
}

function LoadError({ onRetry }: { onRetry: () => void }) {
  return (
    <FullScreenState
      icon="⚠️"
      title="No pudimos cargar el negocio"
      description="El servicio no está respondiendo. Vuelve a intentarlo en un momento."
      action={
        <>
          <button
            type="button"
            onClick={onRetry}
            className="inline-flex min-h-[44px] items-center justify-center rounded-xl bg-brand-500 px-4 text-sm font-semibold text-surface transition hover:bg-brand-600"
          >
            Reintentar
          </button>
          <Link to="/" className={homeLinkClass}>
            Ir a {site.name}
          </Link>
        </>
      }
    />
  )
}

interface BusinessRouteProps {
  slug: string | null
  /** `panel` administra el negocio; `publica` es lo que ve su cliente. */
  view: 'publica' | 'panel'
}

/**
 * Punto de entrada de las rutas de negocio. Resuelve el slug (API + local) y
 * decide qué pintar en cada estado; las páginas de abajo siguen recibiendo un
 * `BusinessConfig` ya resuelto, igual que antes.
 */
export default function BusinessRoute({ slug, view }: BusinessRouteProps) {
  const resolution = useResolvedBusiness(slug)

  switch (resolution.status) {
    case 'loading':
      return <Loading />
    case 'not-found':
      return <NotFound slug={resolution.slug} />
    case 'error':
      return <LoadError onRetry={resolution.retry} />
    case 'success':
      return view === 'panel' ? (
        <BusinessDashboardPage business={resolution.business} />
      ) : (
        <BusinessPublicPage business={resolution.business} />
      )
  }
}
