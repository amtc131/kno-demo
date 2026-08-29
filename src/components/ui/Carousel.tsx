import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react'
import { cn } from '@/lib/cn'

interface CarouselProps {
  /** Una diapositiva por elemento. */
  slides: ReactNode[]
  label: string
  /** Milisegundos entre avances automáticos. 0 lo desactiva. */
  autoplayMs?: number
  className?: string
}

const prefersReducedMotion = () =>
  typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches

/**
 * Carrusel sin dependencias, construido sobre scroll-snap nativo.
 *
 * Apoyarse en el scroll del navegador da gratis el deslizamiento con el dedo,
 * la inercia y el comportamiento nativo en móvil; las flechas y los puntos solo
 * llaman a `scrollTo`. Con una sola diapositiva no se muestran controles.
 */
export function Carousel({ slides, label, autoplayMs = 5500, className }: CarouselProps) {
  const trackRef = useRef<HTMLDivElement>(null)
  const [index, setIndex] = useState(0)
  /** Se pausa mientras el visitante interactúa y se reanuda un rato después. */
  const [paused, setPaused] = useState(false)
  const resumeTimer = useRef<number>()

  const count = slides.length
  const showControls = count > 1

  const goTo = useCallback((target: number) => {
    const node = trackRef.current
    if (!node) return
    const slide = node.children[target] as HTMLElement | undefined
    if (!slide) return

    // El índice se fija ya: así flechas y puntos responden al instante sin
    // esperar al evento de scroll, que el navegador puede retrasar o agrupar.
    setIndex(target)
    node.scrollTo({
      left: slide.offsetLeft - node.offsetLeft,
      behavior: prefersReducedMotion() ? 'auto' : 'smooth',
    })
  }, [])

  // El índice activo se deduce de la posición de scroll: así el swipe manual
  // y los botones comparten una única fuente de verdad.
  useEffect(() => {
    const node = trackRef.current
    if (!node) return

    // El cálculo es una división: se hace en el propio evento. Envolverlo en
    // requestAnimationFrame dejaba el indicador desactualizado cuando el
    // navegador congela los cuadros (pestaña en segundo plano).
    const onScroll = () => {
      const width = node.clientWidth
      if (width === 0) return
      setIndex(Math.round(node.scrollLeft / width))
    }

    onScroll()
    node.addEventListener('scroll', onScroll, { passive: true })
    return () => node.removeEventListener('scroll', onScroll)
  }, [])

  /** Pausa el avance automático y lo reanuda tras unos segundos sin tocar nada. */
  const holdAutoplay = useCallback(() => {
    setPaused(true)
    window.clearTimeout(resumeTimer.current)
    resumeTimer.current = window.setTimeout(() => setPaused(false), 9000)
  }, [])

  useEffect(() => () => window.clearTimeout(resumeTimer.current), [])

  useEffect(() => {
    if (!showControls || paused || autoplayMs <= 0 || prefersReducedMotion()) return
    const timer = window.setInterval(() => {
      const node = trackRef.current
      if (!node) return
      const width = node.clientWidth
      const current = width ? Math.round(node.scrollLeft / width) : 0
      goTo((current + 1) % count)
    }, autoplayMs)
    return () => window.clearInterval(timer)
  }, [showControls, paused, autoplayMs, count, goTo])

  const step = (delta: number) => {
    holdAutoplay()
    goTo((index + delta + count) % count)
  }

  return (
    <section
      className={cn('relative', className)}
      aria-roledescription="carrusel"
      aria-label={label}
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocusCapture={holdAutoplay}
      onPointerDown={holdAutoplay}
    >
      <div
        ref={trackRef}
        className="scrollbar-none flex snap-x snap-mandatory overflow-x-auto overscroll-x-contain"
      >
        {slides.map((slide, i) => (
          <div
            key={i}
            role="group"
            aria-roledescription="diapositiva"
            aria-label={`${i + 1} de ${count}`}
            className="w-full flex-shrink-0 snap-center"
          >
            {slide}
          </div>
        ))}
      </div>

      {showControls && (
        <>
          {/* Flechas laterales: solo desde sm, donde hay margen junto a la diapositiva. */}
          <button
            type="button"
            onClick={() => step(-1)}
            aria-label="Publicación anterior"
            className="absolute left-0 top-1/2 hidden h-10 w-10 -translate-y-1/2 items-center justify-center rounded-lg border border-line bg-surface-panel/90 text-ink-soft backdrop-blur transition duration-150 hover:border-line-strong hover:text-ink sm:-left-4 sm:flex lg:-left-5"
          >
            <svg viewBox="0 0 20 20" className="h-5 w-5" fill="none" aria-hidden="true">
              <path
                d="M12 4l-6 6 6 6"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </button>

          <button
            type="button"
            onClick={() => step(1)}
            aria-label="Publicación siguiente"
            className="absolute right-0 top-1/2 hidden h-10 w-10 -translate-y-1/2 items-center justify-center rounded-lg border border-line bg-surface-panel/90 text-ink-soft backdrop-blur transition duration-150 hover:border-line-strong hover:text-ink sm:-right-4 sm:flex lg:-right-5"
          >
            <svg viewBox="0 0 20 20" className="h-5 w-5" fill="none" aria-hidden="true">
              <path
                d="M8 4l6 6-6 6"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </button>

          {/*
            En móvil las flechas laterales no caben junto a la diapositiva, así que
            se repiten aquí abajo, con área táctil de 44px, a los lados de los puntos.
          */}
          <div className="mt-5 flex items-center justify-center gap-3">
            <button
              type="button"
              onClick={() => step(-1)}
              aria-label="Publicación anterior"
              className="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-xl border border-line bg-surface-panel text-ink-soft transition duration-150 hover:border-line-strong hover:text-ink active:scale-[.98] sm:hidden"
            >
              <svg viewBox="0 0 20 20" className="h-5 w-5" fill="none" aria-hidden="true">
                <path
                  d="M12 4l-6 6 6 6"
                  stroke="currentColor"
                  strokeWidth="1.8"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
              </svg>
            </button>

            <div className="flex items-center justify-center gap-1 sm:gap-2">
              {slides.map((_, i) => (
                <button
                  key={i}
                  type="button"
                  onClick={() => {
                    holdAutoplay()
                    goTo(i)
                  }}
                  aria-label={`Ir a la publicación ${i + 1}`}
                  aria-current={i === index ? 'true' : undefined}
                  // El punto es pequeño, pero el botón que lo contiene mide 44px de alto.
                  className="group flex h-11 items-center justify-center px-1 sm:h-2 sm:px-0"
                >
                  <span
                    aria-hidden="true"
                    className={cn(
                      'block h-2 rounded-full transition-all duration-200',
                      i === index
                        ? 'w-6 bg-brand-500'
                        : 'w-2 bg-line-strong group-hover:bg-ink-muted',
                    )}
                  />
                </button>
              ))}
            </div>

            <button
              type="button"
              onClick={() => step(1)}
              aria-label="Publicación siguiente"
              className="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-xl border border-line bg-surface-panel text-ink-soft transition duration-150 hover:border-line-strong hover:text-ink active:scale-[.98] sm:hidden"
            >
              <svg viewBox="0 0 20 20" className="h-5 w-5" fill="none" aria-hidden="true">
                <path
                  d="M8 4l6 6-6 6"
                  stroke="currentColor"
                  strokeWidth="1.8"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
              </svg>
            </button>
          </div>
        </>
      )}
    </section>
  )
}
