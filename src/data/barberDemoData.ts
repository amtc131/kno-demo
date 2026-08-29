import type { BadgeTone } from '@/components/ui/Badge'

/**
 * Datos de la demo interactiva de barbería (V1).
 *
 * Todo es ficticio pero realista. Cambia este archivo para adaptar la demo a otro
 * negocio: ningún componente tiene textos ni precios escritos directamente.
 */

export interface BarberService {
  id: string
  icon: string
  name: string
  price: number
  duration: string
  description: string
}

/** Estados por los que pasa una atención a lo largo del día. */
export type AttentionStatus =
  | 'PROGRAMADA'
  | 'ESPERANDO'
  | 'EN_ATENCION'
  | 'ATENDIDA'
  | 'CANCELADA'

/** Cómo llegó el cliente: con cita previa o directo al negocio. */
export type AttentionKind = 'cita' | 'sin-cita'

export interface AgendaEntry {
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

export interface Customer {
  id: string
  name: string
  initials: string
  phone?: string
  visits: number
  lastVisit: string
  usualService: string
  history: CustomerVisit[]
}

export interface GalleryPhoto {
  label: string
  from: string
  to: string
  icon: string
}

export const barber = {
  name: 'Barbería El Primo',
  logo: '✂️',
  claim: 'Cortes clásicos, modernos y arreglo de barba.',
  heroTitle: 'Tu próximo corte empieza aquí.',
  heroSubtitle:
    'Cortes clásicos, modernos y arreglo de barba. Atención con cita o disponibilidad del día.',
  rating: '4.9',
  reviews: 128,
  location: {
    area: 'Centro de la comunidad',
    address: 'Av. Juárez 118, Centro',
    reference: 'Frente a la plaza principal',
  },
  // Número de ejemplo. Cambia por el real antes de mostrar la demo a un cliente.
  phone: '5215500000000',
  schedule: {
    // `days`/`hours` se muestran en tarjetas; `spoken*` se usan dentro de frases.
    weekdays: {
      days: 'Lunes — Sábado',
      hours: '9:00 AM — 7:00 PM',
      spokenDays: 'lunes a sábado',
      spokenHours: '9:00 AM a 7:00 PM',
    },
    sunday: { days: 'Domingo', hours: 'Cerrado' },
    note: 'Consulta disponibilidad antes de acudir.',
  },
  promo: {
    title: 'Promoción de la semana',
    text: 'Corte + barba por $150 MXN. Válido de lunes a jueves.',
  },
} as const

/** Hora "actual" de la demo: separa lo ya atendido de las citas por venir. */
export const currentTime = '13:10'

export const services: BarberService[] = [
  {
    id: 'corte',
    icon: '💈',
    name: 'Corte',
    price: 100,
    duration: '30 min',
    description: 'Corte clásico o moderno, lavado y peinado.',
  },
  {
    id: 'corte-barba',
    icon: '🧔',
    name: 'Corte + barba',
    price: 150,
    duration: '45 min',
    description: 'Corte completo con perfilado y arreglo de barba.',
  },
  {
    id: 'infantil',
    icon: '👦',
    name: 'Corte infantil',
    price: 80,
    duration: '25 min',
    description: 'Corte para niños, con paciencia y sin prisas.',
  },
  {
    id: 'barba',
    icon: '🪒',
    name: 'Arreglo de barba',
    price: 70,
    duration: '20 min',
    description: 'Perfilado, recorte y toalla caliente.',
  },
]

export const gallery: GalleryPhoto[] = [
  { label: 'Fade clásico', from: '#1f2937', to: '#4b5563', icon: '💈' },
  { label: 'Barba perfilada', from: '#7c2d12', to: '#b45309', icon: '🧔' },
  { label: 'Corte infantil', from: '#155e75', to: '#0891b2', icon: '👦' },
  { label: 'Diseño a navaja', from: '#3730a3', to: '#6366f1', icon: '🪒' },
  { label: 'Corte texturizado', from: '#374151', to: '#6b7280', icon: '✂️' },
  { label: 'Herramientas', from: '#0f172a', to: '#334155', icon: '🧰' },
]

/** Horarios que ofrece el asistente y el modal de reserva. */
export const availableSlots = ['4:00 PM', '5:00 PM', '6:00 PM'] as const

/**
 * Día de trabajo completo. El dashboard calcula sus cifras a partir de esta lista,
 * así que al registrar una atención nueva los números se mueven solos.
 *
 * Cuadre: 9 cortes + barba ($150) y 5 cortes ($100) atendidos = $1,850.
 */
export const initialAgenda: AgendaEntry[] = [
  // — Atendidos con cita (8) —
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
]

export const initialCustomers: Customer[] = [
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
]

export interface ActivityItem {
  id: string
  time: string
  text: string
}

export const initialActivity: ActivityItem[] = [
  { id: 'act3', time: '13:00', text: 'Nueva cita registrada' },
  { id: 'act2', time: '12:30', text: 'Juan Pérez completó su cita' },
  { id: 'act1', time: '12:15', text: 'Pedro García fue registrado sin cita' },
]

/** Estados por los que pasa una publicación antes de verse en la página pública. */
export type PublicationStatus = 'BORRADOR' | 'APROBADA' | 'PUBLICADA'

export interface Publication {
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

export const publicationStatusMeta: Record<PublicationStatus, { label: string; tone: BadgeTone }> = {
  BORRADOR: { label: 'Borrador', tone: 'neutral' },
  APROBADA: { label: 'Aprobada', tone: 'warning' },
  PUBLICADA: { label: 'Publicada', tone: 'success' },
}

const MINUTE = 60_000
const DAY = 24 * 60 * MINUTE

/** Publicaciones con las que arranca la demo, para que la página no salga vacía. */
export const initialPublications: Publication[] = [
  {
    id: 'pub-1',
    imageUrl: null,
    photo: { label: 'Corte + barba', from: '#1f2937', to: '#4b5563', icon: '💈' },
    title: '🔥 Promoción de la semana',
    content:
      'Corte + barba por $150 MXN.\n\n📍 Barbería El Primo\n📲 Agenda tu cita.\n\n¡Te esperamos! ✂️',
    createdAt: Date.now() - 2 * DAY,
    status: 'PUBLICADA',
  },
  {
    id: 'pub-2',
    imageUrl: null,
    photo: { label: 'Fade clásico', from: '#374151', to: '#6b7280', icon: '✂️' },
    title: '✂️ Nuevo estilo',
    content: 'Mira algunos de nuestros trabajos de esta semana.\n\n📍 Barbería El Primo',
    createdAt: Date.now() - 4 * DAY,
    status: 'PUBLICADA',
  },
  {
    id: 'pub-3',
    imageUrl: null,
    photo: { label: 'Agenda abierta', from: '#155e75', to: '#0891b2', icon: '📅' },
    title: '💈 Agenda abierta',
    content:
      'Tenemos horarios disponibles esta semana.\n\n🕘 Lunes a sábado, 9:00 AM a 7:00 PM\n📲 Aparta tu lugar.',
    createdAt: Date.now() - 6 * DAY,
    status: 'PUBLICADA',
  },
  {
    id: 'pub-4',
    imageUrl: null,
    photo: { label: 'Promoción de agosto', from: '#7c2d12', to: '#b45309', icon: '🧔' },
    title: '💈 Promoción de agosto',
    content: 'Arreglo de barba por $70 MXN durante todo el mes.',
    createdAt: Date.now() - 1 * DAY,
    // Se queda en borrador a propósito: sirve para mostrar el flujo completo.
    status: 'BORRADOR',
  },
]

/** Variantes que alterna el generador de contenido. */
export const postVariants: { title: string; content: string }[] = [
  {
    title: '💈 ¡Promoción de la semana! 🔥',
    content:
      'Corte + barba por solo $150 MXN.\n\n📍 Barbería El Primo\n📲 Agenda tu cita.\n\n¡Te esperamos! ✂️',
  },
  {
    title: '🔥 PROMOCIÓN ESPECIAL',
    content:
      'Corte + barba por $150 MXN.\n\nDale un nuevo estilo a tu semana. ✂️\n\nAgenda tu cita con nosotros.',
  },
  {
    title: '✂️ Esta semana te toca verte bien',
    content:
      'Corte + barba por $150 MXN, con toalla caliente incluida.\n\n📍 Barbería El Primo — Av. Juárez 118\n🕘 Lunes a sábado, 9:00 AM a 7:00 PM\n\nMándanos mensaje y te apartamos tu horario.',
  },
]

/** "Hace unos minutos", "Hace 2 días"… para las tarjetas de la página pública. */
export function relativeTime(timestamp: number): string {
  const diff = Date.now() - timestamp
  if (diff < 5 * MINUTE) return 'Hace unos minutos'
  if (diff < 60 * MINUTE) return `Hace ${Math.round(diff / MINUTE)} minutos`
  if (diff < DAY) return `Hace ${Math.round(diff / (60 * MINUTE))} horas`
  const days = Math.round(diff / DAY)
  return days === 1 ? 'Ayer' : `Hace ${days} días`
}

export const postPlaceholder = 'Corte + barba $150 esta semana'

export const formatMoney = (amount: number): string => `$${amount.toLocaleString('es-MX')}`

/** Convierte "16:00" en "4:00 PM" para las listas que se leen de corrido. */
export function to12h(time: string): string {
  const [rawHour, minute] = time.split(':')
  const hour = Number(rawHour)
  const suffix = hour >= 12 ? 'PM' : 'AM'
  const display = hour % 12 === 0 ? 12 : hour % 12
  return `${display}:${minute} ${suffix}`
}

export const serviceById = (id: string): BarberService =>
  services.find((service) => service.id === id) ?? services[0]

/** Etiquetas y colores de cada estado, en un solo lugar. */
export const statusMeta: Record<AttentionStatus, { label: string; tone: BadgeTone }> = {
  PROGRAMADA: { label: 'Programada', tone: 'neutral' },
  ESPERANDO: { label: 'Esperando', tone: 'warning' },
  EN_ATENCION: { label: 'En atención', tone: 'brand' },
  ATENDIDA: { label: 'Atendida', tone: 'success' },
  CANCELADA: { label: 'Cancelada', tone: 'danger' },
}

export const kindMeta: Record<AttentionKind, { label: string; icon: string }> = {
  cita: { label: 'Cita', icon: '📅' },
  'sin-cita': { label: 'Sin cita', icon: '🚶' },
}

/** Respuestas del asistente. Solo información que el negocio ya declaró. */
export const assistantFallback =
  'No tengo esa información disponible. Puedes contactar directamente con la barbería.'

export const assistantGreeting = [
  '¡Hola! 👋 Bienvenido a Barbería El Primo.',
  '',
  'Puedo ayudarte con precios, horarios, ubicación y disponibilidad de citas.',
  '',
  '¿Qué te gustaría saber?',
]

/** Preguntas sugeridas que aparecen como botones bajo el chat. */
export const assistantSuggestions = [
  '¿Cuánto cuesta corte + barba?',
  '¿A qué hora cierran?',
  '¿Dónde están?',
  'Quiero una cita',
]
