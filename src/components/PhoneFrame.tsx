import type { ReactNode } from 'react'
import { cn } from '@/lib/cn'

interface PhoneFrameProps {
  children: ReactNode
  title: string
  subtitle: string
  className?: string
}

/** Marco de teléfono con barra de conversación, en clave oscura. */
export function PhoneFrame({ children, title, subtitle, className }: PhoneFrameProps) {
  return (
    <div
      className={cn(
        'mx-auto w-full max-w-[340px] rounded-[26px] border-[10px] border-line-strong bg-line-strong p-0 shadow-lift',
        className,
      )}
    >
      <div className="overflow-hidden rounded-[16px] bg-surface">
        {/* Muesca superior del teléfono. */}
        <div className="flex justify-center bg-surface-panel pt-2">
          <span aria-hidden="true" className="h-1 w-16 rounded-full bg-line-strong" />
        </div>

        <div className="flex items-center gap-3 border-b border-line bg-surface-panel px-3 py-2.5">
          <span
            aria-hidden="true"
            className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-full bg-surface-sunken text-base"
          >
            💈
          </span>
          <div className="min-w-0 flex-1">
            <p className="truncate text-sm font-semibold">{title}</p>
            <p className="flex items-center gap-1.5 truncate text-[11px] text-ink-muted">
              <span aria-hidden="true" className="h-1.5 w-1.5 rounded-full bg-mint-500" />
              {subtitle}
            </p>
          </div>
        </div>

        {children}
      </div>
    </div>
  )
}
