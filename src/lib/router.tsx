import { useCallback, useSyncExternalStore, type MouseEvent, type ReactNode } from 'react'
import { cn } from '@/lib/cn'

/**
 * Router mínimo basado en la History API.
 *
 * El proyecto solo necesita dos rutas (la landing y la demo de barbería), así que
 * en lugar de agregar una dependencia se resuelve con ~60 líneas. Si más adelante
 * crecen las rutas (login, panel, multiempresa), este archivo es el único punto
 * que habría que cambiar por react-router.
 */

const listeners = new Set<() => void>()

function emit(): void {
  listeners.forEach((listener) => listener())
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

function getSnapshot(): string {
  return window.location.pathname + window.location.hash
}

if (typeof window !== 'undefined') {
  window.addEventListener('popstate', emit)
}

/** Quita la diagonal final para que "/demo/barberia/" y "/demo/barberia" sean la misma ruta. */
export function normalizePath(pathname: string): string {
  const clean = pathname.replace(/\/+$/, '')
  return clean === '' ? '/' : clean
}

/** Ruta actual, sin hash y normalizada. Se vuelve a renderizar al navegar. */
export function usePathname(): string {
  const location = useSyncExternalStore(subscribe, getSnapshot, getSnapshot)
  return normalizePath(location.split('#')[0])
}

interface NavigateOptions {
  replace?: boolean
}

/** Navega sin recargar la página. Acepta rutas con hash, p. ej. "/#planes". */
export function navigate(to: string, options: NavigateOptions = {}): void {
  const url = new URL(to, window.location.origin)
  const samePage =
    normalizePath(url.pathname) === normalizePath(window.location.pathname) &&
    url.hash === window.location.hash

  if (!samePage) {
    if (options.replace) {
      window.history.replaceState(null, '', url)
    } else {
      window.history.pushState(null, '', url)
    }
    emit()
  }

  // Al cambiar de página se empieza desde arriba; con hash manda el ancla.
  if (url.hash) {
    scrollToAnchor(decodeURIComponent(url.hash.slice(1)))
  } else if (!samePage) {
    window.scrollTo({ top: 0, behavior: 'auto' })
  }
}

/**
 * Desplaza hasta un ancla. Si venimos de otra ruta, la sección todavía no existe
 * en el DOM, así que se reintenta durante unos cuadros hasta que React la monta.
 */
function scrollToAnchor(id: string, attempt = 0): void {
  const target = document.getElementById(id)

  if (target) {
    target.scrollIntoView({ behavior: 'smooth', block: 'start' })
    return
  }

  if (attempt < 20) {
    window.requestAnimationFrame(() => scrollToAnchor(id, attempt + 1))
  }
}

interface LinkProps {
  to: string
  children: ReactNode
  className?: string
  onClick?: () => void
  ariaLabel?: string
}

/**
 * Enlace interno. Se renderiza como <a> real (accesible, se puede abrir en otra
 * pestaña con Ctrl/Cmd + clic) pero intercepta el clic normal para no recargar.
 */
export function Link({ to, children, className, onClick, ariaLabel }: LinkProps) {
  const handleClick = useCallback(
    (event: MouseEvent<HTMLAnchorElement>) => {
      // Respeta Ctrl/Cmd/Shift + clic y el clic con la rueda.
      if (event.defaultPrevented || event.button !== 0) return
      if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return

      event.preventDefault()
      onClick?.()
      navigate(to)
    },
    [to, onClick],
  )

  return (
    <a href={to} onClick={handleClick} aria-label={ariaLabel} className={cn(className)}>
      {children}
    </a>
  )
}
