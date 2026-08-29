import { cn } from '@/lib/cn'

interface CheckProps {
  className?: string
}

/** Palomita usada en listas de características. Decorativa: el texto ya comunica el sentido. */
export function Check({ className }: CheckProps) {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 20 20"
      fill="none"
      className={cn('h-5 w-5 flex-shrink-0', className)}
    >
      <circle cx="10" cy="10" r="10" className="fill-current opacity-15" />
      <path
        d="M6 10.5l2.6 2.6L14 7.6"
        stroke="currentColor"
        strokeWidth="1.9"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  )
}

export function Dash({ className }: CheckProps) {
  return (
    <svg aria-hidden="true" viewBox="0 0 20 20" className={cn('h-5 w-5 flex-shrink-0', className)}>
      <path d="M6 10h8" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" />
    </svg>
  )
}
