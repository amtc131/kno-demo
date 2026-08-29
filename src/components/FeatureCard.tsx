import { Badge } from '@/components/ui/Badge'
import { cn } from '@/lib/cn'

interface FeatureCardProps {
  icon: string
  title: string
  description: string
  /** Lo marca como próximo: todavía no está disponible en KNO. */
  soon?: boolean
  className?: string
}

export function FeatureCard({ icon, title, description, soon, className }: FeatureCardProps) {
  return (
    <article className={cn('card card-hover group h-full p-6', className)}>
      <div className="mb-4 flex items-start justify-between gap-3">
        <div
          aria-hidden="true"
          className={cn(
            'flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-xl text-xl transition duration-300',
            soon ? 'bg-surface-sunken opacity-70' : 'bg-brand-50 group-hover:bg-brand-100',
          )}
        >
          {icon}
        </div>
        {soon && <Badge tone="accent">🔒 Próximamente</Badge>}
      </div>
      <h3 className={cn('text-lg font-bold tracking-tight', soon && 'text-ink-soft')}>{title}</h3>
      <p className={cn('mt-2 text-sm leading-relaxed', soon ? 'text-ink-muted' : 'text-ink-soft')}>
        {description}
      </p>
    </article>
  )
}
