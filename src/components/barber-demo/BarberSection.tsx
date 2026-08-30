import type { ReactNode } from 'react'
import { Reveal } from '@/components/Section'
import { cn } from '@/lib/cn'

interface BarberSectionProps {
  id: string
  eyebrow?: string
  title: string
  subtitle?: ReactNode
  children: ReactNode
  /** `raised` separa la sección del fondo sin recurrir a bordes duros. */
  tone?: 'base' | 'raised'
  className?: string
}

/**
 * Envoltura común de las secciones de la página pública: mismo ritmo vertical,
 * mismo encabezado y la misma aparición suave al entrar en pantalla.
 */
export function BarberSection({
  id,
  eyebrow,
  title,
  subtitle,
  children,
  tone = 'base',
  className,
}: BarberSectionProps) {
  return (
    <section
      id={id}
      className={cn(
        'scroll-mt-20 border-t border-[color:var(--bs-line)]',
        tone === 'raised' && 'bg-[color:var(--bs-raised)]',
        className,
      )}
    >
      <div className="mx-auto w-full max-w-6xl px-4 py-16 sm:px-6 sm:py-20 lg:py-24">
        <Reveal>
          <header className="max-w-2xl">
            {eyebrow && <p className="barber-eyebrow">{eyebrow}</p>}
            <h2 className="barber-display mt-5 text-3xl sm:text-4xl lg:text-5xl">{title}</h2>
            {subtitle && (
              <p className="mt-4 text-[color:var(--bs-text-soft)] sm:text-lg">{subtitle}</p>
            )}
          </header>
        </Reveal>

        <div className="mt-10 sm:mt-12">{children}</div>
      </div>
    </section>
  )
}
