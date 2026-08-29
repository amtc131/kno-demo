export type PlanId = 'presencia' | 'negocio' | 'pro'

/**
 * Etapa real de cada nivel. KNO está en validación: nada de esto se
 * comercializa todavía, así que la etapa sustituye al precio.
 */
export type PlanStage = 'disponible' | 'piloto' | 'proximamente'

export interface Plan {
  id: PlanId
  name: string
  stage: PlanStage
  /** Frase corta que resume el nivel. */
  tagline: string
  /** Qué resuelve este nivel, en una frase. */
  pitch: string
  features: string[]
  ctaLabel: string
  /** 'demo' abre el formulario del piloto; 'info' solo muestra las próximas funciones. */
  ctaAction: 'demo' | 'info'
  highlighted?: boolean
  /** Aviso extra que se muestra bajo las características. */
  note?: string
}

/** Etiqueta visible de cada etapa. La usan las tarjetas y la comparativa. */
export const stageMeta: Record<PlanStage, { label: string; tone: 'success' | 'warning' | 'accent' }> = {
  disponible: { label: 'Disponible', tone: 'success' },
  piloto: { label: 'En desarrollo · Piloto', tone: 'warning' },
  proximamente: { label: 'Próximamente', tone: 'accent' },
}

/**
 * Los tres niveles de KNO. Son capacidades, no paquetes a la venta: durante la
 * etapa piloto no hay precios públicos ni contratación.
 */
export const plans: Plan[] = [
  {
    id: 'presencia',
    name: 'Presencia',
    stage: 'disponible',
    tagline: 'Tu negocio en internet.',
    pitch:
      'Una presencia profesional para que tus clientes encuentren fácilmente tu negocio, servicios, horarios y formas de contacto.',
    features: [
      'Página web',
      'Servicios y precios',
      'Horarios',
      'Ubicación',
      'Galería',
      'WhatsApp',
    ],
    ctaLabel: 'Quiero probar KNO',
    ctaAction: 'demo',
  },
  {
    id: 'negocio',
    name: 'Negocio',
    stage: 'piloto',
    tagline: 'Organiza tu negocio desde un solo lugar.',
    pitch:
      'Administra clientes, citas y contenido mientras KNO te ayuda con tareas del día a día.',
    features: [
      'Agenda',
      'Clientes',
      'Registro de citas',
      'Clientes sin cita',
      'Asistencia con IA',
      'Generación de publicaciones',
      'Panel de administración',
      'Reportes básicos',
    ],
    ctaLabel: 'Quiero probar KNO',
    ctaAction: 'demo',
    highlighted: true,
    note: 'Es lo que estamos probando ahora mismo con negocios reales. Puedes recorrerlo completo en la demostración.',
  },
  {
    id: 'pro',
    name: 'Automatización',
    stage: 'proximamente',
    tagline: 'Automatiza tareas repetitivas.',
    pitch:
      'El siguiente paso de KNO es automatizar procesos para que el negocio pueda ahorrar tiempo y dar mejor atención a sus clientes.',
    features: [
      'Recordatorios',
      'Recuperación de clientes',
      'Fidelización',
      'Promociones',
      'Automatizaciones',
      'Varios empleados',
      'Reportes avanzados',
    ],
    ctaLabel: 'Conocer próximas funciones',
    ctaAction: 'info',
    note: 'Todavía no existe: es la dirección hacia la que estamos construyendo KNO.',
  },
]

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
  { feature: 'Asistencia con IA', presencia: false, negocio: true, pro: 'Avanzada' },
  { feature: 'Citas', presencia: false, negocio: true, pro: true },
  { feature: 'Clientes sin cita', presencia: false, negocio: true, pro: true },
  { feature: 'Clientes', presencia: false, negocio: true, pro: true },
  { feature: 'Recordatorios', presencia: false, negocio: false, pro: 'Automáticos' },
  { feature: 'Contenido', presencia: false, negocio: true, pro: 'Programado' },
  { feature: 'Redes sociales', presencia: false, negocio: false, pro: 'Programación' },
  { feature: 'Reportes', presencia: false, negocio: 'Básicos', pro: 'Avanzados' },
  { feature: 'Automatizaciones', presencia: false, negocio: false, pro: true },
  { feature: 'Fidelización', presencia: false, negocio: false, pro: true },
  { feature: 'Varios empleados', presencia: false, negocio: false, pro: true },
]
