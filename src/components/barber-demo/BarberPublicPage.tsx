import { FloatingWhatsApp } from '@/components/FloatingWhatsApp'
import { BarberContactCta } from '@/components/barber-demo/BarberContactCta'
import { BarberFooter } from '@/components/barber-demo/BarberFooter'
import { BarberHeader } from '@/components/barber-demo/BarberHeader'
import { BarberHero } from '@/components/barber-demo/BarberHero'
import { BusinessOverview } from '@/components/barber-demo/BusinessOverview'
import { Gallery } from '@/components/barber-demo/Gallery'
import { Products } from '@/components/barber-demo/Products'
import { Promotions } from '@/components/barber-demo/Promotions'
import { Schedule } from '@/components/barber-demo/Schedule'
import { Services } from '@/components/barber-demo/Services'
import { Social } from '@/components/barber-demo/Social'
import { Testimonials } from '@/components/barber-demo/Testimonials'
import { useBusiness } from '@/domain/business/BusinessContext'
import { businessWhatsAppLink } from '@/domain/business/format'
import { businessThemeVars } from '@/domain/business/theme'
import { cn } from '@/lib/cn'

interface BarberPublicPageProps {
  /** Abre la reserva de la demo, opcionalmente con un servicio ya elegido. */
  onBook: (serviceId?: string) => void
  /**
   * `true` cuando la página se ve sola en su propia ruta (como la vería un
   * cliente). Dentro del panel se deja en `false` para no soltar un botón
   * flotante encima del dashboard.
   */
  standalone?: boolean
}

/**
 * Plantilla de la página pública de un negocio: lo que ven sus clientes.
 *
 * Es genérica a propósito. No sabe de barberías: renderiza el negocio activo
 * (`useBusiness()`), sea Yin Barber, Salón María o cualquier alta futura. Por eso
 * no hay una página por negocio, sino una sola plantilla y muchas configuraciones.
 *
 * La marca que se ve es la del negocio, no la de KNO — de eso trata la demo. El
 * tema base vive en `.barber-site` (ver index.css) y `theme` lo sobreescribe con
 * variables CSS en línea, así que cambiar de identidad visual no toca ni un
 * componente.
 */
export function BarberPublicPage({ onBook, standalone = false }: BarberPublicPageProps) {
  const business = useBusiness()

  /*
   * Reservas: si el negocio tiene agenda externa (`booking.externalUrl`), todos
   * los botones de "Reservar" la abren en una pestaña nueva. Si no la tiene, se
   * cae al modal de reserva de KNO.
   */
  const book = (serviceId?: string) => {
    if (business.booking.externalUrl) {
      window.open(business.booking.externalUrl, '_blank', 'noopener,noreferrer')
      return
    }
    onBook(serviceId)
  }

  return (
    <div
      className={cn('barber-site', business.theme.texture === 'none' && 'barber-site--flat')}
      style={businessThemeVars(business.theme)}
    >
      <BarberHeader onBook={() => book()} />
      <BarberHero onBook={() => book()} />
      <BusinessOverview onBook={() => book()} />
      <Services onBook={book} />
      <Gallery />
      <Products />
      <Promotions onBook={book} />
      <Testimonials />
      <Social />
      <Schedule />
      <BarberContactCta onBook={() => book()} />
      <BarberFooter />

      {standalone && (
        <FloatingWhatsApp
          href={businessWhatsAppLink(business)}
          label={`Hablar por WhatsApp con ${business.name}`}
        />
      )}
    </div>
  )
}
