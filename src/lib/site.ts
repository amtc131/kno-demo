/**
 * Configuración global del sitio.
 * Cambia aquí el teléfono, el nombre o los enlaces y se actualiza en toda la página.
 */
export const site = {
  name: 'KNO',
  tagline: 'Automatización inteligente para negocios.',
  /** Mensaje principal del hero. */
  headline: 'Tu negocio, más fácil.',
  description: 'Automatización inteligente para negocios.',
  year: 2026,
  // TODO: reemplazar por el número real del negocio (formato internacional, sin signos).
  whatsapp: '5215500000000',
  whatsappMessage: 'Hola, vi su página y me interesa una demostración de KNO para mi negocio.',
  email: 'hola@kno.mx',
} as const

/** Construye el enlace de WhatsApp (wa.me) con mensaje precargado. */
export function whatsappLink(message: string = site.whatsappMessage): string {
  return `https://wa.me/${site.whatsapp}?text=${encodeURIComponent(message)}`
}

export const navLinks = [
  { label: 'Inicio', href: '#inicio' },
  { label: 'Cómo funciona', href: '#como-funciona' },
  { label: 'Servicios', href: '#servicios' },
  { label: 'Qué incluye', href: '#planes' },
  { label: 'Demo', href: '#demo' },
  { label: 'Piloto', href: '#piloto' },
] as const

export const barberDemoPath = '/demo/barberia'

export const footerLinks = [
  { label: 'Inicio', href: '/#inicio' },
  { label: 'Servicios', href: '/#servicios' },
  { label: 'Qué incluye', href: '/#planes' },
  { label: 'Demo', href: '/#demo' },
  { label: 'Piloto', href: '/#piloto' },
  { label: 'Contacto', href: '/#contacto' },
  { label: 'Privacidad', href: '/#privacidad' },
] as const
