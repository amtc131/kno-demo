import { forwardRef, type ButtonHTMLAttributes, type ReactNode } from 'react'
import { cn } from '@/lib/cn'

type Variant = 'primary' | 'secondary' | 'ghost' | 'whatsapp'
type Size = 'md' | 'lg'

const base =
  'inline-flex items-center justify-center gap-2 rounded-xl font-semibold transition duration-200 ' +
  'active:scale-[.98] disabled:pointer-events-none disabled:opacity-60 whitespace-nowrap'

/*
 * El acento (#ff6d5a) es claro: con texto blanco da 2.8:1 y no cumple contraste.
 * Por eso los botones de acento llevan texto casi negro (6.9:1). Lo mismo con
 * el verde de WhatsApp.
 */
const variants: Record<Variant, string> = {
  primary: 'bg-brand-500 text-surface shadow-soft hover:bg-brand-600',
  secondary: 'border border-line-strong bg-surface-panel text-ink hover:border-brand-500 hover:bg-surface-sunken',
  ghost: 'text-ink-soft hover:bg-surface-sunken hover:text-ink',
  whatsapp: 'bg-mint-500 text-surface shadow-soft hover:bg-mint-600',
}

// Altura mínima de 44px: objetivo táctil cómodo en móvil.
const sizes: Record<Size, string> = {
  md: 'min-h-[44px] px-5 text-sm',
  lg: 'min-h-[52px] px-6 text-base',
}

interface CommonProps {
  variant?: Variant
  size?: Size
  className?: string
  children: ReactNode
}

type ButtonProps = CommonProps & ButtonHTMLAttributes<HTMLButtonElement>

/*
 * Con forwardRef para que quien abre un modal pueda devolver el foco al botón
 * al cerrarlo. Sin ref sigue usándose exactamente igual.
 */
export const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
  { variant = 'primary', size = 'md', className, children, ...props },
  ref,
) {
  return (
    <button ref={ref} className={cn(base, variants[variant], sizes[size], className)} {...props}>
      {children}
    </button>
  )
})

interface LinkButtonProps extends CommonProps {
  href: string
  external?: boolean
  onClick?: () => void
  ariaLabel?: string
}

export function LinkButton({
  href,
  external = false,
  variant = 'primary',
  size = 'md',
  className,
  children,
  onClick,
  ariaLabel,
}: LinkButtonProps) {
  return (
    <a
      href={href}
      onClick={onClick}
      aria-label={ariaLabel}
      className={cn(base, variants[variant], sizes[size], className)}
      {...(external ? { target: '_blank', rel: 'noopener noreferrer' } : {})}
    >
      {children}
    </a>
  )
}
