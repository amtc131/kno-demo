export type PlanId = 'presencia' | 'negocio' | 'pro'

/** Un plan «proximamente» se muestra en la página pero todavía no se puede contratar. */
export type PlanStatus = 'disponible' | 'proximamente'

export interface Plan {
  id: PlanId
  name: string
  status: PlanStatus
  /** null en los planes que todavía no tienen precio público. */
  price: number | null
  currency: string
  period: string
  pitch: string
  features: string[]
  /** null cuando el plan aún no se contrata. */
  setupFee: string | null
  ctaLabel: string
  /** 'demo' abre el formulario de contacto; 'info' solo muestra las próximas funciones. */
  ctaAction: 'demo' | 'info'
  highlighted?: boolean
  badge?: string
  /** Aviso extra que se muestra bajo las características. */
  note?: string
}

/** Fuente única de verdad de precios: la usan Pricing, Comparison y el formulario. */
export const plans: Plan[] = [
  {
    id: 'presencia',
    name: 'Plan Presencia',
    status: 'disponible',
    price: 299,
    currency: 'MXN',
    period: '/ mes',
    pitch: 'Para comenzar.',
    features: [
      'Página web profesional',
      'Servicios y precios',
      'Horarios',
      'Ubicación',
      'Galería de fotos',
      'Botón de WhatsApp',
      'Hosting',
      'Mantenimiento básico',
    ],
    setupFee: '$1,000 MXN',
    ctaLabel: 'Comenzar',
    ctaAction: 'demo',
  },
  {
    id: 'negocio',
    name: 'Plan Negocio',
    status: 'disponible',
    price: 599,
    currency: 'MXN',
    period: '/ mes',
    pitch: 'Para negocios que quieren organizar mejor su atención.',
    features: [
      'Todo lo del Plan Presencia',
      'Asistente con IA',
      'Agenda/citas',
      'Clientes',
      'Clientes sin cita',
      'Generación de publicaciones con IA',
      'Panel de administración',
      'Reportes básicos',
    ],
    setupFee: '$2,000 MXN',
    ctaLabel: 'Solicitar demostración',
    ctaAction: 'demo',
    highlighted: true,
    badge: '⭐ Más popular',
  },
  {
    id: 'pro',
    name: 'Plan Pro',
    status: 'proximamente',
    // Sin precio ni configuración inicial: todavía no se contrata.
    price: null,
    currency: 'MXN',
    period: '',
    pitch: 'Para negocios que quieren mayor automatización.',
    features: [
      'Todo lo del Plan Negocio',
      'Automatizaciones avanzadas',
      'Recuperación de clientes',
      'Promociones',
      'Reportes avanzados',
      'Varios empleados',
      'Inventario básico',
      'Publicaciones programadas',
      'Soporte prioritario',
    ],
    setupFee: null,
    ctaLabel: 'Conocer próximas funciones',
    ctaAction: 'info',
    note: 'Estamos desarrollando nuevas herramientas para llevar la automatización de tu negocio al siguiente nivel.',
  },
]

/** Planes que hoy sí se pueden contratar. */
export const availablePlans = plans.filter((plan) => plan.status === 'disponible')

/** Estado de una característica dentro de la tabla comparativa. */
export type FeatureAvailability = true | false | string

export interface ComparisonRow {
  feature: string
  presencia: FeatureAvailability
  negocio: FeatureAvailability
  pro: FeatureAvailability
}

export const comparisonRows: ComparisonRow[] = [
  { feature: 'Página web', presencia: true, negocio: true, pro: true },
  { feature: 'WhatsApp', presencia: 'Botón directo', negocio: true, pro: true },
  { feature: 'IA', presencia: false, negocio: true, pro: 'Avanzada' },
  { feature: 'Citas', presencia: false, negocio: true, pro: true },
  { feature: 'Clientes sin cita', presencia: false, negocio: true, pro: true },
  { feature: 'Clientes', presencia: false, negocio: true, pro: true },
  { feature: 'Recordatorios', presencia: false, negocio: false, pro: 'Automáticos' },
  { feature: 'Contenido', presencia: false, negocio: true, pro: 'Programado' },
  { feature: 'Redes sociales', presencia: false, negocio: false, pro: 'Programación' },
  { feature: 'Reportes', presencia: false, negocio: 'Básicos', pro: 'Avanzados' },
  { feature: 'Automatizaciones', presencia: false, negocio: false, pro: true },
  { feature: 'Inventario', presencia: false, negocio: false, pro: 'Básico' },
  { feature: 'Varios empleados', presencia: false, negocio: false, pro: true },
]

export const formatPrice = (price: number): string => `$${price.toLocaleString('es-MX')}`
