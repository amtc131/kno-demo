import type { PlanId } from '@/data/plans'
import { navigate } from '@/lib/router'

/**
 * Puente ligero entre los botones "Solicitar demostración" y el formulario.
 * Evita pasar props por toda la página y deja el formulario listo para
 * conectarse después a un backend sin tocar el resto de las secciones.
 */
export const DEMO_REQUEST_EVENT = 'localadmin:demo-request'

export interface DemoRequestDetail {
  plan?: PlanId
}

/** Avisa al formulario y lo trae a la vista. Devuelve false si aún no está montado. */
function deliver(detail: DemoRequestDetail): boolean {
  const target = document.getElementById('contacto')
  if (!target) return false

  window.dispatchEvent(new CustomEvent<DemoRequestDetail>(DEMO_REQUEST_EVENT, { detail }))
  target.scrollIntoView({ behavior: 'smooth', block: 'start' })
  return true
}

/**
 * Lleva al formulario de contacto y, si se indica, preselecciona un plan.
 * Si se llama desde otra ruta (por ejemplo la demo de barbería), primero
 * regresa a la landing y espera a que el formulario exista.
 */
export function requestDemo(detail: DemoRequestDetail = {}): void {
  if (deliver(detail)) return

  navigate('/')

  // La landing se está montando: reintentamos durante unos cuadros.
  let attempts = 0
  const retry = () => {
    if (deliver(detail) || attempts >= 20) return
    attempts += 1
    window.requestAnimationFrame(retry)
  }
  window.requestAnimationFrame(retry)
}
