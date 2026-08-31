import AdminPanelPage from '@/routes/AdminPanelPage'
import BusinessRoute from '@/routes/BusinessRoute'
import LandingPage from '@/routes/LandingPage'
import LoginPage from '@/routes/LoginPage'
import { AuthProvider } from '@/domain/auth/AuthProvider'
import { businessRegistry, DEMO_BUSINESS_ID } from '@/domain/business/registry'
import { slugFromPathname } from '@/domain/business/resolveBusiness'
import { usePathname } from '@/lib/router'

/**
 * Rutas de la aplicación. La landing sigue siendo la página principal.
 *
 * Las rutas de negocio no se escriben una por una: se resuelven a partir del
 * slug (ver `useResolvedBusiness`), de modo que dar de alta un negocio nuevo no
 * añade rutas ni páginas.
 */
export const routes = {
  landing: '/',
  /** Rutas históricas de la demo. Se conservan para no romper enlaces existentes. */
  legacyDemo: '/demo/barberia',
  legacyDemoSite: '/demo/barberia/pagina',
  /** Sesión real del dueño. No confundir con /{slug}/panel, que es la demo. */
  login: '/login',
  panel: '/panel',
} as const

/** Sufijo de la ruta del panel de la demo: /{slug}/panel */
const DASHBOARD_SEGMENT = 'panel'

/** Slug del negocio de la demo, para las rutas históricas. */
const demoSlug = businessRegistry.find((b) => b.id === DEMO_BUSINESS_ID)?.slug ?? null

export default function App() {
  const pathname = usePathname()

  /*
   * Login y panel son las únicas rutas con sesión, así que solo ellas montan el
   * AuthProvider: las páginas públicas no deben preguntar por la identidad del
   * visitante ni gastar una petición en ello.
   */
  if (pathname === routes.login || pathname === routes.panel) {
    return (
      <AuthProvider>
        {pathname === routes.login ? <LoginPage /> : <AdminPanelPage />}
      </AuthProvider>
    )
  }

  // — Rutas históricas de la demo, para que los enlaces publicados sigan vivos —
  if (pathname === routes.legacyDemoSite) {
    return <BusinessRoute slug={demoSlug} view="publica" />
  }
  if (pathname === routes.legacyDemo) {
    return <BusinessRoute slug={demoSlug} view="panel" />
  }

  /*
   * Resolución por URL. Hoy solo entra el slug; el día que se conecten dominios
   * propios se resolverá también por hostname sin tocar las páginas.
   */
  const segments = pathname.replace(/^\/+/, '').split('/')
  const slug = slugFromPathname(pathname)

  if (!slug) {
    return <LandingPage />
  }

  /*
   * Cualquier otra ruta se trata como un negocio: si el slug no existe ni en la
   * API ni en local, `BusinessRoute` muestra "negocio no encontrado" en lugar de
   * dejar la landing en una URL que no le corresponde.
   */
  return (
    <BusinessRoute slug={slug} view={segments[1] === DASHBOARD_SEGMENT ? 'panel' : 'publica'} />
  )
}
