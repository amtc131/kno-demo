import type { ReactNode } from 'react'
import { cn } from '@/lib/cn'
import { useInView } from '@/hooks/useInView'

interface SectionProps {
  id?: string
  className?: string
  children: ReactNode
  /** Fondo alternado para separar secciones sin usar bordes duros. */
  tone?: 'white' | 'soft'
}

export function Section({ id, className, children, tone = 'white' }: SectionProps) {
  return (
    <section
      id={id}
      className={cn(
        'py-16 sm:py-20 lg:py-28',
        tone === 'soft' && 'bg-surface-soft',
        className,
      )}
    >
      <div className="container-page">{children}</div>
    </section>
  )
}

interface SectionHeaderProps {
  eyebrow?: string
  title: ReactNode
  subtitle?: ReactNode
  align?: 'center' | 'left'
  className?: string
}

export function SectionHeader({
  eyebrow,
  title,
  subtitle,
  align = 'center',
  className,
}: SectionHeaderProps) {
  return (
    <header
      className={cn(
        'flex flex-col gap-4',
        align === 'center' ? 'items-center text-center' : 'items-start text-left',
        className,
      )}
    >
      {eyebrow && <p className="eyebrow">{eyebrow}</p>}
      <h2 className="max-w-3xl text-balance text-3xl font-extrabold leading-tight tracking-tight sm:text-4xl lg:text-[2.75rem]">
        {title}
      </h2>
      {subtitle && (
        <p className="max-w-2xl text-base leading-relaxed text-ink-soft sm:text-lg">{subtitle}</p>
      )}
    </header>
  )
}

interface RevealProps {
  children: ReactNode
  className?: string
  /** Retraso en milisegundos para escalonar la aparición de varias tarjetas. */
  delay?: number
}

/** Envuelve contenido para que aparezca con un fade-up al entrar en pantalla. */
export function Reveal({ children, className, delay = 0 }: RevealProps) {
  const { ref, inView } = useInView<HTMLDivElement>()

  return (
    <div
      ref={ref}
      className={cn(inView ? 'animate-fade-up' : 'opacity-0', className)}
      style={inView && delay ? { animationDelay: `${delay}ms` } : undefined}
    >
      {children}
    </div>
  )
}
