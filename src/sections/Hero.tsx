import { LinkButton } from '@/components/Button'
import { DashboardMockup } from '@/components/DashboardMockup'
import { NodeFlow, type FlowNode } from '@/components/ui/NodeFlow'
import { Link } from '@/lib/router'
import { barberDemoPath, site } from '@/lib/site'

/** Flujo que resume el producto: pregunta → asistente → agenda → cliente. */
const heroFlow: FlowNode[] = [
  { icon: '💬', label: 'Tu cliente pregunta', caption: 'Precios, horarios, disponibilidad' },
  { icon: '🤖', label: 'El asistente responde', caption: 'Con los datos de tu negocio', highlight: true },
  { icon: '📅', label: 'La cita queda en tu agenda', caption: 'Con o sin cita previa' },
  { icon: '👥', label: 'El cliente queda registrado', caption: 'Historial y visitas' },
]

export function Hero() {
  return (
    <section id="inicio" className="relative overflow-hidden border-b border-line">
      {/* Aurora de color + retícula encima: lienzo de herramienta de automatización. */}
      <div aria-hidden="true" className="aurora absolute inset-0 -z-10" />
      <div
        aria-hidden="true"
        className="absolute inset-0 -z-10 bg-grid-dots opacity-60"
        style={{ backgroundSize: '22px 22px' }}
      />
      {/*
        En oscuro no hace falta velo bajo el texto: los resplandores van a
        opacidad tan baja que la copia sigue cayendo sobre casi negro.
      */}

      {/* Fundido al fondo para entregar limpia la siguiente sección. */}
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 bottom-0 -z-10 h-24 bg-gradient-to-b from-transparent to-surface"
      />

      <div className="container-page pb-16 pt-24 sm:pb-20 sm:pt-28 lg:pb-24 lg:pt-32">
        <div className="grid items-start gap-12 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.05fr)] lg:gap-16">
          <div className="animate-fade-up">
            <div className="flex flex-wrap items-center gap-2">
              <p className="eyebrow">
                <span className="h-1.5 w-1.5 rounded-full bg-mint-500" aria-hidden="true" />
                {site.tagline}
              </p>
              <p className="eyebrow border-warn-500/30 bg-warn-500/10 text-warn-500">
                🚀 Etapa piloto
              </p>
            </div>

            <h1 className="mt-5 text-balance text-4xl font-extrabold leading-[1.05] tracking-tight sm:text-5xl lg:text-[3.5rem]">
              {site.headline}
            </h1>

            <p className="mt-5 max-w-xl text-base leading-relaxed text-ink-soft sm:text-lg">
              Una plataforma para ayudar a pequeños negocios a organizar clientes, citas, contenido
              y tareas del día a día.
            </p>

            <div className="mt-8 flex flex-col gap-3 sm:flex-row sm:items-center">
              {/* CTA principal: lleva a la demostración interactiva. */}
              <Link
                to={barberDemoPath}
                className="inline-flex min-h-[52px] w-full items-center justify-center gap-2 rounded-xl bg-brand-500 px-6 text-base font-semibold text-surface shadow-soft transition duration-200 hover:bg-brand-600 hover:shadow-lift active:scale-[.98] sm:w-auto"
              >
                Ver demostración
                <span aria-hidden="true">→</span>
              </Link>
              <LinkButton
                href="#capacidades"
                variant="secondary"
                size="lg"
                className="w-full sm:w-auto"
              >
                Conocer KNO
              </LinkButton>
            </div>

            <p className="mt-6 text-sm text-ink-muted">
              Estamos construyendo KNO con negocios reales.{' '}
              <a
                href="#piloto"
                className="font-semibold text-brand-600 underline underline-offset-4 transition hover:text-brand-700"
              >
                Conoce el programa piloto
              </a>
            </p>
          </div>

          {/* Columna visual: flujo de nodos + panel real del producto. */}
          <div className="animate-fade-up space-y-5 [animation-delay:120ms]">
            <div className="card p-4 sm:p-5">
              <div className="mb-4 flex items-center gap-2">
                <span
                  aria-hidden="true"
                  className="h-2 w-2 animate-pulse-node rounded-full bg-accent-500"
                />
                <p className="text-xs font-semibold uppercase tracking-wide text-ink-muted">
                  Así trabaja por ti
                </p>
              </div>
              <NodeFlow nodes={heroFlow} />
            </div>

            <DashboardMockup />
          </div>
        </div>
      </div>
    </section>
  )
}
