import { scope } from '@/domain/business/tenant'
import type {
  ActivityItem,
  Appointment,
  BusinessConfig,
  BusinessProduct,
  BusinessService,
  Customer,
  Publication,
} from '@/domain/business/types'

/**
 * Yin Barber — negocio de la demostración.
 *
 * Todo es real salvo la operación del día (agenda, clientes y actividad), que es
 * un día de ejemplo para que el panel tenga cifras que mover. Este archivo es la
 * única fuente de verdad del negocio: página pública, panel y asistente leen de
 * aquí. Para dar de alta otro negocio se copia la forma, no los datos.
 */
const ID = 'yin-barber'

const DAY = 24 * 60 * 60_000

/*
 * Servicios, precios y duraciones reales del negocio. Los ids `corte` y
 * `corte-barba` se conservan porque la agenda de la demo ya los referencia.
 */
const services = scope<BusinessService>(ID, [
  {
    id: 'corte',
    icon: '💈',
    name: 'Corte de cabello básico',
    price: 100,
    duration: '30 min',
    description: 'Corte clásico o moderno, lavado y peinado.',
  },
  {
    id: 'corte-moderno',
    icon: '✂️',
    name: 'Corte moderno',
    price: 120,
    duration: '45 min',
    description: 'Corte con acabado y perfilado a detalle.',
  },
  {
    id: 'corte-barba',
    icon: '🧔',
    name: 'Servicio de barba y corte',
    price: 180,
    duration: '1 hora',
    description: 'Corte completo con perfilado y arreglo de barba.',
  },
])

/*
 * El negocio todavía no tiene catálogo de productos, así que la lista va vacía
 * a propósito: la sección muestra "Próximamente" en lugar de inventar productos
 * que la barbería no vende. Al llenar este arreglo, la cuadrícula aparece sola.
 */
const products: BusinessProduct[] = scope<BusinessProduct>(ID, [])

/**
 * Día de trabajo completo. El panel calcula sus cifras a partir de esta lista,
 * así que al registrar una atención nueva los números se mueven solos.
 *
 * Cuadre: 9 servicios de barba y corte ($180) y 5 cortes ($100) atendidos = $2,120.
 */
const appointments = scope<Appointment>(ID, [
  // — Atendidos —
  { id: 'a1', time: '09:15', customer: 'Héctor Pineda', serviceId: 'corte-barba', kind: 'sin-cita', status: 'ATENDIDA' },
  { id: 'a2', time: '09:30', customer: 'Ricardo Mena', serviceId: 'corte-barba', kind: 'cita', status: 'ATENDIDA' },
  { id: 'a3', time: '10:15', customer: 'Emilio Salas', serviceId: 'corte', kind: 'sin-cita', status: 'ATENDIDA' },
  { id: 'a4', time: '10:30', customer: 'Andrés Soto', serviceId: 'corte-barba', kind: 'cita', status: 'ATENDIDA' },
  { id: 'a5', time: '11:00', customer: 'Fernando Ruiz', serviceId: 'corte', kind: 'cita', status: 'ATENDIDA' },
  { id: 'a6', time: '11:15', customer: 'Óscar Vega', serviceId: 'corte-barba', kind: 'cita', status: 'ATENDIDA' },
  { id: 'a7', time: '11:30', customer: 'Pedro García', phone: '555-123-4567', serviceId: 'corte', kind: 'sin-cita', status: 'ATENDIDA' },
  { id: 'a8', time: '11:45', customer: 'Marcos Téllez', serviceId: 'corte-barba', kind: 'sin-cita', status: 'ATENDIDA' },
  { id: 'a9', time: '12:10', customer: 'Raúl Campos', serviceId: 'corte', kind: 'cita', status: 'ATENDIDA' },
  { id: 'a10', time: '12:20', customer: 'Sergio Nava', serviceId: 'corte-barba', kind: 'cita', status: 'ATENDIDA' },
  { id: 'a11', time: '12:40', customer: 'Iván Cortés', serviceId: 'corte-barba', kind: 'cita', status: 'ATENDIDA' },
  { id: 'a12', time: '12:50', customer: 'Alan Robles', serviceId: 'corte-barba', kind: 'sin-cita', status: 'ATENDIDA' },
  { id: 'a13', time: '13:00', customer: 'Tomás Rivas', serviceId: 'corte', kind: 'cita', status: 'ATENDIDA' },
  { id: 'a14', time: '13:05', customer: 'Beto Márquez', serviceId: 'corte-barba', kind: 'sin-cita', status: 'ATENDIDA' },

  // — En curso y por atender —
  { id: 'b1', time: '09:00', customer: 'Juan Pérez', phone: '555-987-6543', serviceId: 'corte', kind: 'cita', status: 'PROGRAMADA' },
  { id: 'b2', time: '10:00', customer: 'Miguel López', phone: '555-222-1188', serviceId: 'corte-barba', kind: 'cita', status: 'EN_ATENCION' },
  { id: 'b3', time: '10:45', customer: 'Diego Fuentes', serviceId: 'corte', kind: 'cita', status: 'CANCELADA' },
  { id: 'b4', time: '12:00', customer: 'Luis Hernández', serviceId: 'corte-barba', kind: 'sin-cita', status: 'ESPERANDO' },

  // — Citas de la tarde —
  { id: 'c1', time: '16:00', customer: 'Juan Pérez', phone: '555-987-6543', serviceId: 'corte', kind: 'cita', status: 'PROGRAMADA' },
  { id: 'c2', time: '17:00', customer: 'Miguel López', phone: '555-222-1188', serviceId: 'corte-barba', kind: 'cita', status: 'PROGRAMADA' },
  { id: 'c3', time: '18:00', customer: 'Carlos Ramírez', phone: '555-345-2211', serviceId: 'corte', kind: 'cita', status: 'PROGRAMADA' },
])

const customers = scope<Customer>(ID, [
  {
    id: 'pedro',
    name: 'Pedro García',
    initials: 'PG',
    phone: '555-123-4567',
    visits: 12,
    lastVisit: 'Hoy',
    usualService: 'Corte',
    history: [
      { date: 'Hoy, 11:30', service: 'Corte', amount: 100 },
      { date: '14 de julio', service: 'Corte', amount: 100 },
      { date: '18 de junio', service: 'Corte + barba', amount: 150 },
      { date: '20 de mayo', service: 'Corte', amount: 100 },
    ],
  },
  {
    id: 'juan',
    name: 'Juan Pérez',
    initials: 'JP',
    phone: '555-987-6543',
    visits: 8,
    lastVisit: 'Hace 28 días',
    usualService: 'Corte',
    history: [
      { date: '31 de julio', service: 'Corte', amount: 100 },
      { date: '2 de julio', service: 'Corte', amount: 100 },
      { date: '5 de junio', service: 'Corte + barba', amount: 150 },
    ],
  },
  {
    id: 'miguel',
    name: 'Miguel López',
    initials: 'ML',
    phone: '555-222-1188',
    visits: 15,
    lastVisit: 'Hoy',
    usualService: 'Corte + barba',
    history: [
      { date: 'Hoy, 10:00', service: 'Corte + barba', amount: 150 },
      { date: '16 de agosto', service: 'Corte + barba', amount: 150 },
      { date: '2 de agosto', service: 'Arreglo de barba', amount: 70 },
      { date: '19 de julio', service: 'Corte + barba', amount: 150 },
    ],
  },
  {
    id: 'luis',
    name: 'Luis Hernández',
    initials: 'LH',
    // Sin teléfono a propósito: llegó sin cita y no lo dejó.
    visits: 3,
    lastVisit: 'Hoy',
    usualService: 'Corte + barba',
    history: [
      { date: 'Hoy, 12:00', service: 'Corte + barba', amount: 150 },
      { date: '10 de agosto', service: 'Corte', amount: 100 },
    ],
  },
  {
    id: 'carlos',
    name: 'Carlos Ramírez',
    initials: 'CR',
    phone: '555-345-2211',
    visits: 5,
    lastVisit: 'Hace 45 días',
    usualService: 'Corte',
    history: [
      { date: '14 de julio', service: 'Corte', amount: 100 },
      { date: '12 de junio', service: 'Corte', amount: 100 },
    ],
  },
])

const activity = scope<ActivityItem>(ID, [
  { id: 'act3', time: '13:00', text: 'Nueva cita registrada' },
  { id: 'act2', time: '12:30', text: 'Juan Pérez completó su cita' },
  { id: 'act1', time: '12:15', text: 'Pedro García fue registrado sin cita' },
])

/** Publicaciones con las que arranca la demo, para que la página no salga vacía. */
const publications = scope<Publication>(ID, [
  {
    id: 'pub-1',
    imageUrl: null,
    photo: { label: 'Barba y corte', from: '#1c1c1c', to: '#454545', icon: '💈' },
    title: '💈 Barba y corte',
    content:
      'Barba y corte por $180 MXN.\n\n📍 Yin Barber\n📲 Agenda tu cita.\n\n¡Te esperamos! ✂️',
    createdAt: Date.now() - 2 * DAY,
    status: 'PUBLICADA',
  },
  {
    id: 'pub-2',
    imageUrl: null,
    photo: { label: 'Fade clásico', from: '#141414', to: '#383838', icon: '✂️' },
    title: '✂️ Nuevo estilo',
    content: 'Mira algunos de nuestros trabajos de esta semana.\n\n📍 Yin Barber',
    createdAt: Date.now() - 4 * DAY,
    status: 'PUBLICADA',
  },
  {
    id: 'pub-3',
    imageUrl: null,
    photo: { label: 'Agenda abierta', from: '#15191d', to: '#3a444d', icon: '📅' },
    title: '💈 Agenda abierta',
    content:
      'Tenemos horarios disponibles esta semana.\n\n🕘 Lunes a viernes, 8:00 AM a 5:00 PM\n📲 Aparta tu lugar.',
    createdAt: Date.now() - 6 * DAY,
    status: 'PUBLICADA',
  },
  {
    id: 'pub-4',
    imageUrl: null,
    photo: { label: 'Arreglo de barba', from: '#221a11', to: '#4d3a23', icon: '🧔' },
    title: '💈 Arreglo de barba',
    content: 'Perfilado y arreglo de barba, incluido en el servicio completo.',
    createdAt: Date.now() - 1 * DAY,
    // Se queda en borrador a propósito: sirve para mostrar el flujo completo.
    status: 'BORRADOR',
  },
])

export const yinBarber: BusinessConfig = {
  id: ID,
  slug: 'yin-barber',
  name: 'Yin Barber',
  legalName: 'Yin Barber Barbería y Peluquería',
  logo: '💈',
  description: 'Cortes, barba y cuidado personal.',
  category: 'Barbería y peluquería',

  /** Teléfono real, en formato internacional para wa.me y tel:. */
  phone: '5215500000000',
  phoneDisplay: '+52 55 0000 0000',
  whatsapp: '5215500000000',
  whatsappMessage: 'Hola, quiero agendar una cita en Yin Barber.',

  location: {
    /*
     * El negocio no tiene una dirección escrita publicada, así que la única
     * fuente de la ubicación es su enlace de Google Maps. No se inventa calle
     * ni número: los botones de "Cómo llegar" abren este enlace.
     */
    address: null,
    mapsUrl: 'https://maps.app.goo.gl/2csDNMS4w5YAgdPQ6',
    note: 'Abre la ubicación en Google Maps para llegar.',
  },

  schedule: {
    // `days`/`hours` se muestran en tarjetas; `spoken*` se usan dentro de frases.
    open: {
      days: 'Lunes — Viernes',
      hours: '8:00 AM — 5:00 PM',
      spokenDays: 'lunes a viernes',
      spokenHours: '8:00 AM a 5:00 PM',
    },
    closed: { days: 'Sábado y Domingo', hours: 'Cerrado' },
    note: 'Consulta disponibilidad antes de acudir.',
  },

  hero: {
    title: 'Estilo que habla por ti.',
    subtitle: 'Cortes, barba y cuidado personal para que salgas con el estilo que buscas.',
    /*
     * Sin `src`: la foto que había aquí se borró del repositorio y apuntar a un
     * archivo inexistente pintaba una imagen rota en cada carga. El marcador con
     * degradado es el estado que el diseño ya contempla. `focus` se va con ella:
     * solo tiene sentido al recortar una foto real.
     */
    photo: {
      label: 'Yin Barber',
      from: '#2a2a2a',
      to: '#5a5248',
      icon: '💈',
    },
  },

  services,
  products,

  /*
   * Galería local. Solo es el respaldo temporal de la sección "Trabajos": lo
   * que se muestra normalmente sale de la API (ver `useGallery`).
   *
   * Ninguna entrada lleva `src` a propósito. Las fotos que había aquí se
   * borraron del repositorio, y apuntar a archivos inexistentes pintaba
   * imágenes rotas; sin `src`, cada tarjeta cae en el marcador con degradado,
   * que es el estado que el diseño ya contempla. Cuando el negocio vuelva a
   * tener fotos, entran por la API, no por este archivo.
   */
  gallery: [
    { label: 'Corte moderno', from: '#1c1c1c', to: '#454545', icon: '💈' },
    { label: 'Nuestro espacio', from: '#141414', to: '#383838', icon: '🪑' },
    { label: 'Corte de cabello', from: '#221a11', to: '#4d3a23', icon: '✂️' },
    { label: 'Barba y corte', from: '#1a1815', to: '#484038', icon: '🧔' },
  ],

  promotions: {
    /*
     * Servicio que la página destaca. No es un descuento: el negocio no tiene
     * ninguna promoción publicada, así que se presenta como servicio destacado
     * con su precio real.
     */
    featured: {
      title: 'Servicio destacado',
      text: 'Barba y corte completo, con perfilado a detalle.',
      serviceId: 'corte-barba',
    },
  },

  /*
   * Reseñas reales de clientes. Va vacío porque la página de reservas todavía no
   * tiene reseñas publicadas y no se inventan nombres ni comentarios.
   */
  testimonials: [],

  /*
   * Redes del negocio. Se dejan en `null` a propósito: todavía no hay cuentas
   * conectadas y no se inventan URLs.
   */
  socialLinks: [
    { id: 'instagram', label: 'Instagram', icon: '📷', url: null },
    { id: 'facebook', label: 'Facebook', icon: '📘', url: null },
    { id: 'tiktok', label: 'TikTok', icon: '🎵', url: null },
  ],

  booking: {
    externalUrl: 'https://efrain02j4.setmore.com/',
    availableSlots: ['2:00 PM', '3:00 PM', '4:00 PM'],
  },

  assistant: {
    greeting: [
      '¡Hola! 👋 Bienvenido a Yin Barber.',
      '',
      'Puedo ayudarte con precios, horarios, ubicación y disponibilidad de citas.',
      '',
      '¿Qué te gustaría saber?',
    ],
    suggestions: [
      '¿Cuánto cuesta corte + barba?',
      '¿A qué hora cierran?',
      '¿Dónde están?',
      'Quiero una cita',
    ],
    fallback:
      'No tengo esa información disponible. Puedes contactar directamente con la barbería.',
  },

  content: {
    postVariants: [
      {
        title: '💈 Barba y corte completo',
        content:
          'Barba y corte por solo $180 MXN.\n\n📍 Yin Barber\n📲 Agenda tu cita.\n\n¡Te esperamos! ✂️',
      },
      {
        title: '✂️ Barba y corte',
        content:
          'Barba y corte por $180 MXN.\n\nDale un nuevo estilo a tu semana. ✂️\n\nAgenda tu cita con nosotros.',
      },
      {
        title: '✂️ Esta semana te toca verte bien',
        content:
          'Barba y corte por $180 MXN, con perfilado a detalle.\n\n📍 Yin Barber\n🕘 Lunes a viernes, 8:00 AM a 5:00 PM\n\nMándanos mensaje y te apartamos tu horario.',
      },
    ],
    postPlaceholder: 'Barba y corte $180 esta semana',
  },

  /** Oscuro, premium y urbano: es la identidad de la barbería, no la de KNO. */
  theme: {
    primaryColor: '#c8a45c',
    primaryStrong: '#ddbc7c',
    background: '#0a0a0a',
    surface: '#111111',
    surfaceAlt: '#171717',
    raised: '#101010',
    text: '#f5f5f5',
    textSoft: '#a3a3a3',
    line: 'rgba(245, 245, 245, 0.09)',
    lineStrong: 'rgba(245, 245, 245, 0.16)',
    scrim: 'rgba(10, 10, 10, 0.92)',
    glass: 'rgba(17, 17, 17, 0.74)',
    texture: 'grain',
  },

  /*
   * Vacío a propósito: www.yinbarber.mx todavía no está conectado. Cuando lo
   * esté, se agrega aquí y `resolveBusiness({ hostname })` lo encuentra sin
   * tocar componentes ni rutas.
   */
  domains: [],

  seed: {
    /** Hora "actual" de la demo: separa lo ya atendido de las citas por venir. */
    currentTime: '13:10',
    appointments,
    customers,
    activity,
    publications,
  },
}
