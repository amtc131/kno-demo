import { Reveal, Section } from '@/components/Section'
import { NodeFlow, type FlowNode } from '@/components/ui/NodeFlow'
import { Link } from '@/lib/router'
import { barberDemoPath } from '@/lib/site'

const preview: FlowNode[] = [
  { icon: '🌐', label: 'Página del negocio' },
  { icon: '🤖', label: 'Asistente', highlight: true },
  { icon: '📅', label: 'Agenda del día' },
  { icon: '📊', label: 'Panel', caption: 'Todo en un tablero' },
]

/** CTA destacado hacia la demostración interactiva. */
export function DemoCta() {
  return (
    <Section id="demo-cta">
      <Reveal>
        <div className="card relative overflow-hidden p-6 sm:p-10 lg:p-12">
          <div aria-hidden="true" className="canvas absolute inset-0 -z-10 opacity-70" />

          <div className="grid items-center gap-10 lg:grid-cols-[minmax(0,1fr)_minmax(0,340px)] lg:gap-14">
            <div>
              <p className="eyebrow">Demostración interactiva</p>

              <h2 className="mt-5 text-balance text-3xl font-extrabold leading-tight tracking-tight sm:text-4xl">
                Conoce cómo funciona
              </h2>

              <p className="mt-4 max-w-xl leading-relaxed text-ink-soft">
                Conoce cómo KNO puede ayudar a un negocio real: página pública, asistente, agenda,
                publicaciones y panel, todo en una demostración que puedes recorrer.
              </p>

              <div className="mt-8">
                <Link
                  to={barberDemoPath}
                  className="inline-flex min-h-[52px] w-full items-center justify-center gap-2 rounded-xl bg-brand-500 px-6 text-base font-semibold text-surface shadow-soft transition duration-200 hover:bg-brand-600 hover:shadow-lift active:scale-[.98] sm:w-auto"
                >
                  💈 Ver demostración
                  <span aria-hidden="true">→</span>
                </Link>
              </div>

              <p className="mt-4 text-sm text-ink-muted">
                La barbería es el primer negocio con el que estamos validando KNO. Datos de ejemplo:
                no se guarda nada ni se envía a ningún lado.
              </p>
            </div>

            <NodeFlow nodes={preview} />
          </div>
        </div>
      </Reveal>
    </Section>
  )
}
