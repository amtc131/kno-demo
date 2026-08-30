import { sessionBusiness } from '@/domain/business/session'
import {
  businessDashboardPath,
  businessPublicPath,
} from '@/domain/business/resolveBusiness'

/**
 * Configuración global del sitio.
 * Cambia aquí el teléfono, el nombre o los enlaces y se actualiza en toda la página.
 *
 * Ojo: esto es KNO (la plataforma), no un negocio. Los datos de cada negocio
 * viven en su `BusinessConfig` (ver `@/domain/business`).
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

/** Negocio que la landing enseña como demostración. */
const demoBusiness = sessionBusiness()

export const navLinks = [
  { label: 'Inicio', href: '#inicio' },
  { label: 'Cómo funciona', href: '#como-funciona' },
  { label: 'Servicios', href: '#servicios' },
  { label: 'Qué incluye', href: '#planes' },
  { label: 'Demo', href: '#demo' },
  { label: 'Piloto', href: '#piloto' },
] as const

/*
 * Rutas del negocio de la demostración. Se derivan del negocio registrado, no se
 * escriben a mano: si cambia su slug, los enlaces de la landing lo siguen solos.
 */
export const barberDemoPath = businessDashboardPath(demoBusiness)

export const footerLinks = [
  { label: 'Inicio', href: '/#inicio' },
  { label: 'Servicios', href: '/#servicios' },
  { label: 'Qué incluye', href: '/#planes' },
  { label: 'Demo', href: '/#demo' },
  { label: 'Piloto', href: '/#piloto' },
  { label: 'Contacto', href: '/#contacto' },
  { label: 'Privacidad', href: '/#privacidad' },
] as const

/** Página pública del negocio de la demo, en su propia ruta. */
export const barberSitePath = businessPublicPath(demoBusiness)
