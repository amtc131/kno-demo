/**
 * Tipos del dominio "negocio" (multi-tenant).
 *
 * KNO administra varios negocios desde una sola aplicación: no hay una app por
 * negocio ni componentes duplicados. Todo lo que distingue a un negocio de otro
 * vive en su `BusinessConfig`; los componentes son los mismos para todos.
 *
 * Regla de aislamiento: cada registro que un negocio puede crear o modificar
 * (citas, clientes, publicaciones, actividad) lleva su `businessId`. Los
 * catálogos (servicios, productos) también lo llevan, porque más adelante
 * vivirán en tablas propias y no dentro de la configuración.
 */

export type BusinessId = string

/** Todo registro que pertenece a un negocio y nunca debe mezclarse con otro. */
export interface TenantRecord {
  businessId: BusinessId
}

/* ————————————————— Catálogo ————————————————— */

export interface BusinessService extends TenantRecord {
  id: string
  icon: string
  name: string
  price: number
  duration: string
  description: string
}

export interface BusinessProduct extends TenantRecord {
  id: string
  icon: string
  name: string
  description: string
  price: number
}

export interface GalleryPhoto {
  label: string
  /**
   * Texto alternativo. Si falta se usa `label`, que es lo que hacían todas las
   * fotos antes de que la galería pudiera venir de la API con su propio `alt`.
   */
  alt?: string
  /**
   * Archivo real de la foto, servido desde `public/` o por el servicio de
   * imágenes. Mientras sea undefined se pinta el marcador con degradado
   * (`from`/`to`).
   */
  src?: string
  /**
   * Punto de la foto que debe quedar siempre visible al recortar
   * (`object-position`). Por defecto, el centro.
   */
  focus?: string
  from: string
  to: string
  icon: string
}

export interface SocialLink {
  id: string
  label: string
  icon: string
  /** URL real del negocio. `null` mientras la cuenta no esté conectada en KNO. */
  url: string | null
}

export interface Testimonial {
  id: string
  name: string
  /** Foto del cliente. `null` mientras no haya una imagen real. */
  avatar: string | null
  text: string
  /** Calificación de 1 a 5. */
  rating: number
}

/* ————————————————— Operación diaria ————————————————— */

/** Estados por los que pasa una atención a lo largo del día. */
export type AttentionStatus =
  | 'PROGRAMADA'
  | 'ESPERANDO'
  | 'EN_ATENCION'
  | 'ATENDIDA'
  | 'CANCELADA'

/** Cómo llegó el cliente: con cita previa o directo al negocio. */
export type AttentionKind = 'cita' | 'sin-cita'

export interface Appointment extends TenantRecord {
  id: string
  /** Hora en formato 24 h (HH:MM) para poder ordenar y comparar. */
  time: string
  customer: string
  phone?: string
  serviceId: string
  kind: AttentionKind
  status: AttentionStatus
}

export interface CustomerVisit {
  date: string
  service: string
  amount: number
}

export interface Customer extends TenantRecord {
  id: string
  name: string
  initials: string
  phone?: string
  visits: number
  lastVisit: string
  usualService: string
  history: CustomerVisit[]
}

export interface ActivityItem extends TenantRecord {
  id: string
  time: string
  text: string
}

/** Estados por los que pasa una publicación antes de verse en la página pública. */
export type PublicationStatus = 'BORRADOR' | 'APROBADA' | 'PUBLICADA'

export interface Publication extends TenantRecord {
  id: string
  /** Foto subida por el dueño (URL local). Si es null se usa `photo` como respaldo visual. */
  imageUrl: string | null
  photo?: GalleryPhoto
  title: string
  content: string
  /** Marca de tiempo para ordenar y mostrar "hace un momento". */
  createdAt: number
  status: PublicationStatus
}

/* ————————————————— Configuración del negocio ————————————————— */

export interface ScheduleBlock {
  days: string
  hours: string
  /** Redacción para meter dentro de una frase ("de lunes a viernes"). */
  spokenDays?: string
  spokenHours?: string
}

export interface BusinessSchedule {
  open: ScheduleBlock
  closed: ScheduleBlock
  note: string
}

export interface BusinessLocation {
  /** Dirección escrita. `null` cuando el negocio no la tiene publicada. */
  address: string | null
  mapsUrl: string
  note: string
}

/**
 * Identidad visual del negocio. Se traduce a las variables CSS que ya usa
 * `.barber-site`, así que cambiar de tema no toca ningún componente.
 */
export interface BusinessTheme {
  primaryColor: string
  primaryStrong: string
  background: string
  surface: string
  surfaceAlt: string
  raised: string
  text: string
  textSoft: string
  line: string
  lineStrong: string
  /** Fondo del header al desplazar. */
  scrim: string
  /** Cristal de las tarjetas flotantes del hero. */
  glass: string
  /** Familia tipográfica; undefined hereda la de la aplicación. */
  typography?: string
  /** Grano de fondo. `none` deja la superficie limpia (temas claros). */
  texture: 'grain' | 'none'
}

/** Datos con los que arranca la demo de un negocio (hoy en memoria, sin base de datos). */
export interface BusinessSeed {
  /** Hora "actual" de la demo: separa lo ya atendido de las citas por venir. */
  currentTime: string
  appointments: Appointment[]
  customers: Customer[]
  activity: ActivityItem[]
  publications: Publication[]
}

/**
 * Configuración completa de un negocio. Es la única fuente de verdad: la página
 * pública, el panel y el asistente leen de aquí y de ningún otro lado.
 */
export interface BusinessConfig {
  id: BusinessId
  /** Identificador de la URL pública: kno.mx/{slug} */
  slug: string
  name: string
  /** Nombre completo o razón comercial, para encabezados y pie. */
  legalName: string
  /** Emoji o ruta de imagen. */
  logo: string
  description: string
  category: string

  /** Formato internacional sin signos, para `tel:` y `wa.me`. */
  phone: string
  phoneDisplay: string
  whatsapp: string
  whatsappMessage: string

  location: BusinessLocation
  schedule: BusinessSchedule

  hero: {
    title: string
    subtitle: string
    photo: GalleryPhoto
  }

  services: BusinessService[]
  products: BusinessProduct[]
  gallery: GalleryPhoto[]

  promotions: {
    /** Servicio o promoción destacada de la página. `null` si no hay ninguna. */
    featured: { title: string; text: string; serviceId: string } | null
  }

  testimonials: Testimonial[]
  socialLinks: SocialLink[]

  booking: {
    /** Agenda externa del negocio. `null` usa el modal de reserva de la demo. */
    externalUrl: string | null
    availableSlots: string[]
  }

  assistant: {
    greeting: string[]
    suggestions: string[]
    fallback: string
  }

  /** Textos que alimentan el generador de publicaciones del panel. */
  content: {
    postVariants: { title: string; content: string }[]
    postPlaceholder: string
  }

  theme: BusinessTheme

  /**
   * Dominios propios que deben resolver a este negocio (etapa siguiente).
   * Hoy va vacío a propósito: no hay DNS, ni certificados, ni API de hosting.
   * Ver `resolveBusiness()`.
   */
  domains: string[]

  seed: BusinessSeed
}
