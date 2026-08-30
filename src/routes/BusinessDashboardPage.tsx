import { useEffect, useState } from 'react'
import { Button } from '@/components/Button'
import { AdminDashboard } from '@/components/barber-demo/AdminDashboard'
import { Agenda } from '@/components/barber-demo/Agenda'
import { AppShell } from '@/components/barber-demo/AppShell'
import { AssistantDemo } from '@/components/barber-demo/AssistantDemo'
import { BarberPublicPage } from '@/components/barber-demo/BarberPublicPage'
import { BookingModal } from '@/components/barber-demo/BookingModal'
import { CustomerList } from '@/components/barber-demo/CustomerList'
import { BarberDemoProvider } from '@/components/barber-demo/DemoState'
import { demoViews, type DemoView } from '@/components/barber-demo/DemoNav'
import { PostGenerator } from '@/components/barber-demo/PostGenerator'
import { Reports } from '@/components/barber-demo/Reports'
import { Settings } from '@/components/barber-demo/Settings'
import { BusinessProvider } from '@/domain/business/BusinessContext'
import { businessPublicPath } from '@/domain/business/resolveBusiness'
import type { BusinessConfig } from '@/domain/business/types'
import { Link } from '@/lib/router'
import { requestDemo } from '@/lib/demoRequest'
import { site } from '@/lib/site'

/**
 * Vista previa de la página pública dentro del panel: el marco de navegador deja
 * claro que es el sitio del negocio, no una sección más del dashboard.
 */
function PublicSitePreview({
  business,
  onBook,
}: {
  business: BusinessConfig
  onBook: (serviceId?: string) => void
}) {
  return (
    <div className="overflow-hidden rounded-2xl border border-line shadow-soft">
      <div className="flex items-center gap-2 border-b border-line bg-surface-soft px-4 py-3">
        <span className="h-2.5 w-2.5 rounded-full bg-danger-500/60" aria-hidden="true" />
        <span className="h-2.5 w-2.5 rounded-full bg-warn-500/60" aria-hidden="true" />
        <span className="h-2.5 w-2.5 rounded-full bg-mint-500/60" aria-hidden="true" />
        <span className="ml-2 min-w-0 flex-1 truncate rounded-md bg-surface-panel px-2.5 py-1 text-[11px] text-ink-muted shadow-ring">
          Página pública de {business.name}
        </span>
        <Link
          to={businessPublicPath(business)}
          className="flex-shrink-0 rounded-md px-2 py-1 text-[11px] font-semibold text-ink-soft transition hover:text-ink"
        >
          Abrir página ↗
        </Link>
      </div>

      <BarberPublicPage onBook={onBook} />
    </div>
  )
}

function DashboardContent({ business }: { business: BusinessConfig }) {
  const [view, setView] = useState<DemoView>('inicio')
  const [booking, setBooking] = useState(false)
  const [bookingService, setBookingService] = useState<string | undefined>()

  // Título propio de la ruta; al salir se restaura el de la landing.
  useEffect(() => {
    const previous = document.title
    document.title = `Panel — ${business.name} · ${site.name}`
    return () => {
      document.title = previous
    }
  }, [business])

  const openBooking = (serviceId?: string) => {
    setBookingService(serviceId)
    setBooking(true)
  }

  /** Abre la página pública y baja hasta las promociones. */
  const goToPromotions = () => {
    setView('publica')
    // La sección se monta en el siguiente render, por eso se espera un cuadro.
    window.requestAnimationFrame(() => {
      window.requestAnimationFrame(() => {
        document
          .getElementById('barberia-promociones')
          ?.scrollIntoView({ behavior: 'smooth', block: 'start' })
      })
    })
  }

  const hint = demoViews.find((item) => item.id === view)?.hint

  return (
    <AppShell active={view} onChange={setView}>
      <div className="space-y-6">
        {hint && <p className="max-w-2xl text-sm leading-relaxed text-ink-soft">{hint}</p>}

        {/* La `key` reinicia el estado interno de cada vista al cambiar de sección. */}
        {view === 'inicio' && <AdminDashboard key="inicio" />}
        {view === 'agenda' && <Agenda key="agenda" />}
        {view === 'clientes' && <CustomerList key="clientes" />}
        {view === 'asistente' && <AssistantDemo key="asistente" />}
        {view === 'publicaciones' && (
          <PostGenerator key="publicaciones" onGoPublic={goToPromotions} />
        )}
        {view === 'reportes' && <Reports key="reportes" />}
        {view === 'publica' && (
          <PublicSitePreview key="publica" business={business} onBook={openBooking} />
        )}
        {view === 'configuracion' && <Settings key="configuracion" />}

        {/* Cierre comercial: barra discreta para no competir con el producto. */}
        <section className="panel mt-8 flex flex-col gap-4 p-5 lg:flex-row lg:items-center lg:gap-6">
          <div className="min-w-0 flex-1">
            <h2 className="font-bold tracking-tight">Una herramienta que crece contigo</h2>
            <p className="mt-1 text-sm leading-relaxed text-ink-soft">
              Esta es nuestra primera versión. Continuaremos incorporando nuevas funciones y
              servicios según las necesidades de nuestros clientes.
            </p>
          </div>

          <div className="flex flex-shrink-0 flex-col gap-2 sm:flex-row">
            <Button onClick={() => requestDemo()} className="w-full sm:w-auto">
              Quiero una demostración
            </Button>
            <Link
              to="/"
              className="inline-flex min-h-[44px] w-full items-center justify-center rounded-xl border border-line bg-surface-panel px-4 text-sm font-semibold transition duration-200 hover:border-line-strong hover:bg-surface-soft sm:w-auto"
            >
              Volver a {site.name}
            </Link>
          </div>
        </section>
      </div>

      <BookingModal
        open={booking}
        onClose={() => setBooking(false)}
        initialServiceId={bookingService}
      />
    </AppShell>
  )
}

/**
 * Panel de administración de UN negocio.
 *
 * Es la misma pantalla para todos: recibe el negocio ya resuelto y solo muestra
 * sus datos. Cuando exista autenticación, el negocio vendrá de la sesión del
 * usuario (`sessionBusiness()` en `@/domain/business/session`) en lugar de la
 * ruta, y nada más de esta página tendrá que cambiar.
 */
export default function BusinessDashboardPage({ business }: { business: BusinessConfig }) {
  return (
    <BusinessProvider business={business}>
      <BarberDemoProvider key={business.id}>
        <DashboardContent business={business} />
      </BarberDemoProvider>
    </BusinessProvider>
  )
}
