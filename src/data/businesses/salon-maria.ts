import { scope } from '@/domain/business/tenant'
import type {
  BusinessConfig,
  BusinessProduct,
  BusinessService,
} from '@/domain/business/types'

/**
 * Salón María — negocio de ejemplo.
 *
 * NO es un cliente real: existe para demostrar que la misma aplicación sirve a
 * varios negocios y que sus datos no se mezclan. Su día arranca vacío a
 * propósito (sin agenda, sin clientes, sin publicaciones), que es justo el
 * estado de un negocio recién dado de alta en KNO.
 *
 * Para quitarlo basta con borrar este archivo y su línea en `registry.ts`: no
 * hay ningún componente ni ruta que dependa de él.
 */
const ID = 'salon-maria'

const services = scope<BusinessService>(ID, [
  {
    id: 'corte-dama',
    icon: '💇',
    name: 'Corte de dama',
    price: 150,
    duration: '45 min',
    description: 'Corte, lavado y secado.',
  },
  {
    id: 'tinte',
    icon: '🎨',
    name: 'Tinte',
    price: 450,
    duration: '2 horas',
    description: 'Aplicación de color con tratamiento.',
  },
  {
    id: 'manicure',
    icon: '💅',
    name: 'Manicure',
    price: 180,
    duration: '1 hora',
    description: 'Manicure completo con esmaltado.',
  },
])

const products: BusinessProduct[] = scope<BusinessProduct>(ID, [])

export const salonMaria: BusinessConfig = {
  id: ID,
  slug: 'salon-maria',
  name: 'Salón María',
  legalName: 'Salón María — Estética y Belleza',
  logo: '💇',
  description: 'Estética, color y cuidado del cabello.',
  category: 'Salón de belleza',

  // Datos de ejemplo: el negocio todavía no está dado de alta de verdad.
  phone: '5215500000000',
  phoneDisplay: '+52 55 0000 0000',
  whatsapp: '5215500000000',
  whatsappMessage: 'Hola, quiero agendar una cita en Salón María.',

  location: {
    address: null,
    mapsUrl: 'https://maps.google.com/',
    note: 'Ubicación pendiente de configurar.',
  },

  schedule: {
    open: {
      days: 'Martes — Sábado',
      hours: '10:00 AM — 7:00 PM',
      spokenDays: 'martes a sábado',
      spokenHours: '10:00 AM a 7:00 PM',
    },
    closed: { days: 'Domingo y Lunes', hours: 'Cerrado' },
    note: 'Consulta disponibilidad antes de acudir.',
  },

  hero: {
    title: 'Tu estilo, a tu manera.',
    subtitle: 'Color, corte y cuidado del cabello con atención personalizada.',
    // Sin fotografía todavía: se pinta el marcador con degradado.
    photo: { label: 'Salón María', from: '#f3e3e8', to: '#d8b3c2', icon: '💇' },
  },

  services,
  products,

  gallery: [
    { label: 'Nuestro espacio', from: '#f6ecef', to: '#dcc2cd', icon: '🪞' },
    { label: 'Color', from: '#f2e6ea', to: '#cfa9ba', icon: '🎨' },
    { label: 'Peinado', from: '#f7f0ec', to: '#dbc4b6', icon: '💇' },
  ],

  // Sin promoción destacada: la sección se salta el bloque en lugar de inventar una.
  promotions: { featured: null },

  testimonials: [],

  socialLinks: [
    { id: 'instagram', label: 'Instagram', icon: '📷', url: null },
    { id: 'facebook', label: 'Facebook', icon: '📘', url: null },
  ],

  // Sin agenda externa: los botones abren el modal de reserva de KNO.
  booking: {
    externalUrl: null,
    availableSlots: ['11:00 AM', '1:00 PM', '5:00 PM'],
  },

  assistant: {
    greeting: [
      '¡Hola! 👋 Bienvenida a Salón María.',
      '',
      'Puedo ayudarte con precios, horarios y disponibilidad de citas.',
      '',
      '¿Qué te gustaría saber?',
    ],
    suggestions: ['¿Cuánto cuesta un tinte?', '¿A qué hora abren?', 'Quiero una cita'],
    fallback:
      'No tengo esa información disponible. Puedes contactar directamente con el salón.',
  },

  content: {
    postVariants: [
      {
        title: '💇 Corte y color',
        content: 'Renueva tu look esta semana.\n\n📍 Salón María\n📲 Agenda tu cita.',
      },
    ],
    postPlaceholder: 'Corte y color esta semana',
  },

  /** Claro y cálido: la misma plantilla, otra identidad. */
  theme: {
    primaryColor: '#b8557a',
    primaryStrong: '#93405f',
    background: '#fbf7f5',
    surface: '#ffffff',
    surfaceAlt: '#f4ecea',
    raised: '#f7f0ee',
    text: '#2a2024',
    textSoft: '#6f6167',
    line: 'rgba(42, 32, 36, 0.10)',
    lineStrong: 'rgba(42, 32, 36, 0.20)',
    scrim: 'rgba(251, 247, 245, 0.92)',
    glass: 'rgba(255, 255, 255, 0.80)',
    texture: 'none',
  },

  domains: [],

  seed: {
    currentTime: '13:10',
    appointments: [],
    customers: [],
    activity: [],
    publications: [],
  },
}
