import { useEffect, useState } from 'react'
import { BarberPublicPage } from '@/components/barber-demo/BarberPublicPage'
import { BookingModal } from '@/components/barber-demo/BookingModal'
import { BarberDemoProvider } from '@/components/barber-demo/DemoState'
import { BusinessProvider } from '@/domain/business/BusinessContext'
import type { BusinessConfig } from '@/domain/business/types'

function PublicPageContent({ business }: { business: BusinessConfig }) {
  const [booking, setBooking] = useState(false)
  const [bookingService, setBookingService] = useState<string | undefined>()

  // Título propio de la ruta; al salir se restaura el anterior.
  useEffect(() => {
    const previous = document.title
    document.title = `${business.name} — ${business.description}`
    return () => {
      document.title = previous
    }
  }, [business])

  const openBooking = (serviceId?: string) => {
    setBookingService(serviceId)
    setBooking(true)
  }

  return (
    <>
      <BarberPublicPage standalone onBook={openBooking} />
      <BookingModal
        open={booking}
        onClose={() => setBooking(false)}
        initialServiceId={bookingService}
      />
    </>
  )
}

/**
 * Página pública de un negocio en su propia ruta (kno.mx/{slug}), tal como la
 * vería un cliente: sin panel, sin sidebar y sin marca de KNO alrededor.
 *
 * Es una sola ruta para todos los negocios. El negocio llega ya resuelto desde
 * `App.tsx` (ver `resolveBusiness`), y la `key` del provider reinicia el estado
 * al pasar de un negocio a otro para que nunca se arrastren datos ajenos.
 *
 * Comparte el estado del negocio (`BarberDemoProvider`) porque las promociones
 * salen de sus publicaciones y la reserva entra en su misma agenda.
 */
export default function BusinessPublicPage({ business }: { business: BusinessConfig }) {
  return (
    <BusinessProvider business={business}>
      <BarberDemoProvider key={business.id}>
        <PublicPageContent business={business} />
      </BarberDemoProvider>
    </BusinessProvider>
  )
}
