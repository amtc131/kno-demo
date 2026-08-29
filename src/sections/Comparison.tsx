import { Check, Dash } from '@/components/Check'
import { Reveal, Section, SectionHeader } from '@/components/Section'
import { comparisonRows, plans, type FeatureAvailability, type Plan } from '@/data/plans'
import { cn } from '@/lib/cn'

/** Precio del plan o "Próximamente" cuando todavía no se contrata. */
function planLabel(plan: Plan): string {
  if (plan.status === 'proximamente' || plan.price === null) return 'Próximamente'
  return `$${plan.price.toLocaleString('es-MX')} / mes`
}

/** Representa el estado de una característica: incluida, no incluida o con matiz. */
function Availability({ value, label }: { value: FeatureAvailability; label: string }) {
  if (value === true) {
    return (
      <>
        <Check className="mx-auto text-mint-600" />
        <span className="sr-only">Incluido en {label}</span>
      </>
    )
  }

  if (value === false) {
    return (
      <>
        <Dash className="mx-auto text-line-strong" />
        <span className="sr-only">No incluido en {label}</span>
      </>
    )
  }

  return <span className="text-xs font-semibold text-ink-soft">{value}</span>
}

export function Comparison() {
  return (
    <Section id="comparacion" tone="soft">
      <SectionHeader
        eyebrow="Comparación"
        title="Qué incluye cada plan."
        subtitle="Un vistazo rápido para ver hasta dónde llega cada opción."
      />

      {/* Escritorio y tablet: tabla con encabezado fijo al desplazar. */}
      <Reveal className="mt-12 hidden md:block">
        <div className="card overflow-hidden">
          <table className="w-full border-collapse text-sm">
            <caption className="sr-only">
              Comparación de características entre los planes Presencia, Negocio y Pro
            </caption>
            <thead>
              <tr className="border-b border-line bg-surface-soft">
                <th scope="col" className="px-5 py-4 text-left font-bold">
                  Característica
                </th>
                {plans.map((plan) => (
                  <th
                    key={plan.id}
                    scope="col"
                    className={cn(
                      'px-4 py-4 text-center font-bold',
                      plan.highlighted && 'bg-brand-50 text-brand-800',
                    )}
                  >
                    {plan.name.replace('Plan ', '')}
                    <span className="mt-0.5 block text-xs font-medium text-ink-muted">
                      {planLabel(plan)}
                    </span>
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {comparisonRows.map((row, index) => (
                <tr
                  key={row.feature}
                  className={cn('border-b border-line-soft last:border-0', index % 2 === 1 && 'bg-surface-soft/50')}
                >
                  <th scope="row" className="px-5 py-3.5 text-left font-medium">
                    {row.feature}
                  </th>
                  <td className="px-4 py-3.5 text-center">
                    <Availability value={row.presencia} label="Presencia" />
                  </td>
                  <td className="bg-brand-50/40 px-4 py-3.5 text-center">
                    <Availability value={row.negocio} label="Negocio" />
                  </td>
                  <td className="px-4 py-3.5 text-center">
                    <Availability value={row.pro} label="Pro" />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Reveal>

      {/* Móvil: una tarjeta por plan, más legible que desplazar una tabla ancha. */}
      <div className="mt-12 space-y-4 md:hidden">
        {plans.map((plan, planIndex) => (
          <Reveal key={plan.id} delay={planIndex * 80}>
            <article
              className={cn('card overflow-hidden', plan.highlighted && 'border-brand-500 ring-1 ring-brand-500')}
            >
              <header
                className={cn(
                  'flex items-baseline justify-between gap-3 border-b border-line px-5 py-4',
                  plan.highlighted ? 'bg-brand-50' : 'bg-surface-soft',
                )}
              >
                <h3 className="font-bold tracking-tight">{plan.name}</h3>
                <p className="whitespace-nowrap text-sm font-semibold text-ink-soft">
                  {planLabel(plan)}
                </p>
              </header>
              <ul className="divide-y divide-line-soft">
                {comparisonRows.map((row) => {
                  const value = row[plan.id]
                  return (
                    <li key={row.feature} className="flex items-center gap-3 px-5 py-3">
                      <span
                        className={cn(
                          'min-w-0 flex-1 text-sm',
                          value === false ? 'text-ink-muted' : 'font-medium',
                        )}
                      >
                        {row.feature}
                      </span>
                      <span className="flex-shrink-0 text-right">
                        <Availability value={value} label={plan.name} />
                      </span>
                    </li>
                  )
                })}
              </ul>
            </article>
          </Reveal>
        ))}
      </div>
    </Section>
  )
}
