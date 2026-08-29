import { useState } from 'react'
import { Button } from '@/components/Button'
import { Check } from '@/components/Check'
import { Modal } from '@/components/Modal'
import { Badge } from '@/components/ui/Badge'
import { Reveal, Section, SectionHeader } from '@/components/Section'
import { formatPrice, plans, type Plan, type PlanId } from '@/data/plans'
import { requestDemo } from '@/lib/demoRequest'
import { cn } from '@/lib/cn'

/** Punto de color que identifica cada plan de un vistazo. */
const planDot: Record<PlanId, string> = {
  presencia: 'bg-mint-500',
  negocio: 'bg-brand-500',
  pro: 'bg-accent-500',
}

function PlanCard({ plan, onShowUpcoming }: { plan: Plan; onShowUpcoming: (plan: Plan) => void }) {
  const soon = plan.status === 'proximamente'

  return (
    <article
      className={cn(
        'card relative flex h-full flex-col p-6',
        plan.highlighted
          ? 'border-brand-300 shadow-lift ring-1 ring-brand-200'
          : 'card-hover',
        soon && 'bg-surface-soft',
      )}
    >
      {plan.badge && (
        <span className="absolute -top-3 left-6 whitespace-nowrap rounded-md bg-brand-500 px-2.5 py-1 text-[11px] font-bold uppercase tracking-wide text-surface shadow-soft">
          {plan.badge}
        </span>
      )}

      <div className="flex items-center gap-2.5">
        <span aria-hidden="true" className={cn('h-2.5 w-2.5 rounded-full', planDot[plan.id])} />
        <h3 className="text-base font-bold tracking-tight">{plan.name}</h3>
        {soon && (
          <Badge tone="accent" className="ml-auto">
            🔒 Próximamente
          </Badge>
        )}
      </div>

      <p className="mt-2 text-sm leading-relaxed text-ink-soft">{plan.pitch}</p>

      {soon || plan.price === null ? (
        <p className="mt-6 text-2xl font-extrabold tracking-tight text-ink-muted">
          Precio por definir
        </p>
      ) : (
        <p className="mt-6 flex flex-wrap items-baseline gap-x-1.5">
          <span className="text-4xl font-extrabold tracking-tight">{formatPrice(plan.price)}</span>
          <span className="text-sm font-semibold text-ink-muted">{plan.currency}</span>
          <span className="text-sm text-ink-muted">{plan.period}</span>
        </p>
      )}

      <div className="my-6 h-px bg-line" aria-hidden="true" />

      <ul className="flex-1 space-y-2.5">
        {plan.features.map((feature) => (
          <li key={feature} className="flex items-start gap-2.5 text-sm leading-relaxed">
            {soon ? (
              <span
                aria-hidden="true"
                className="mt-0.5 flex h-4 w-4 flex-shrink-0 items-center justify-center text-[11px] text-ink-muted"
              >
                🔒
              </span>
            ) : (
              <Check
                className={cn('mt-px h-4 w-4', plan.highlighted ? 'text-brand-600' : 'text-mint-600')}
              />
            )}
            <span className={soon ? 'text-ink-muted' : 'text-ink-soft'}>{feature}</span>
          </li>
        ))}
      </ul>

      {plan.note && (
        <p className="mt-5 rounded-xl border border-accent-200 bg-accent-50 px-4 py-3 text-sm leading-relaxed text-accent-800">
          {plan.note}
        </p>
      )}

      <div className="mt-6">
        {soon ? (
          <>
            <Button
              variant="secondary"
              size="lg"
              onClick={() => onShowUpcoming(plan)}
              className="w-full"
            >
              {plan.ctaLabel}
            </Button>
            <p className="mt-3 text-center text-xs text-ink-muted">
              Todavía no está disponible para contratación.
            </p>
          </>
        ) : (
          <>
            <Button
              size="lg"
              variant={plan.highlighted ? 'primary' : 'secondary'}
              onClick={() => requestDemo({ plan: plan.id })}
              className="w-full"
            >
              {plan.ctaLabel}
            </Button>
            {plan.setupFee && (
              <p className="mt-3 text-center text-xs text-ink-muted">
                Configuración inicial:{' '}
                <span className="font-semibold text-ink-soft">{plan.setupFee}</span>
              </p>
            )}
          </>
        )}
      </div>
    </article>
  )
}

export function Pricing() {
  const [upcoming, setUpcoming] = useState<Plan | null>(null)

  return (
    <Section id="planes" tone="soft">
      <SectionHeader
        eyebrow="Planes"
        title="Elige el plan que necesitas."
        subtitle="Precios en pesos mexicanos, mes con mes. Puedes empezar con lo básico y crecer después."
      />

      <div className="mt-14 grid grid-cols-1 gap-5 lg:grid-cols-3">
        {plans.map((plan, index) => (
          <Reveal key={plan.id} delay={index * 80} className="h-full min-w-0">
            <PlanCard plan={plan} onShowUpcoming={setUpcoming} />
          </Reveal>
        ))}
      </div>

      <p className="mx-auto mt-8 max-w-2xl text-center text-sm text-ink-muted">
        La configuración inicial es un pago único e incluye la puesta en marcha de tu página, tus
        servicios y tus datos. Puedes cambiar o cancelar tu plan cuando quieras.
      </p>

      {/* Solo informa: desde aquí no se contrata nada. */}
      <Modal open={Boolean(upcoming)} onClose={() => setUpcoming(null)} title="Próximas funciones">
        {upcoming && (
          <div className="p-5 sm:p-6">
            <p className="leading-relaxed text-ink-soft">{upcoming.note}</p>

            <h3 className="mt-5 text-sm font-bold uppercase tracking-wide text-ink-muted">
              En lo que estamos trabajando
            </h3>
            <ul className="mt-3 space-y-2.5">
              {upcoming.features.map((feature) => (
                <li key={feature} className="flex items-start gap-2.5 text-sm leading-relaxed">
                  <span aria-hidden="true" className="mt-0.5 text-[11px]">
                    🔒
                  </span>
                  <span className="text-ink-soft">{feature}</span>
                </li>
              ))}
            </ul>

            <p className="mt-5 rounded-xl border border-warn-500/30 bg-warn-50 px-4 py-3 text-sm leading-relaxed text-warn-500">
              El {upcoming.name} todavía no está disponible para contratación. Si te interesa,
              podemos avisarte cuando lo esté.
            </p>

            <div className="mt-5 flex flex-col gap-2 sm:flex-row">
              <Button variant="secondary" onClick={() => setUpcoming(null)} className="w-full">
                Cerrar
              </Button>
              <Button
                onClick={() => {
                  setUpcoming(null)
                  requestDemo()
                }}
                className="w-full"
              >
                Avísenme cuando esté
              </Button>
            </div>
          </div>
        )}
      </Modal>
    </Section>
  )
}
