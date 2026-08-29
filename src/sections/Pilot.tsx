import { Button, LinkButton } from '@/components/Button'
import { WhatsAppIcon } from '@/components/icons'
import { Reveal, Section, SectionHeader } from '@/components/Section'
import { businessTypes } from '@/data/content'
import { requestDemo } from '@/lib/demoRequest'
import { whatsappLink } from '@/lib/site'

/**
 * De dónde sale KNO y con quién se está probando. Va después de la demo:
 * primero se ve el producto, luego en qué etapa está.
 */
export function BuiltWithBusinesses() {
  return (
    <Section id="validacion">
      <SectionHeader
        eyebrow="Cómo nace KNO"
        title="Construido con negocios reales."
        subtitle="KNO nace de problemas reales que enfrentan pequeños negocios todos los días: administrar citas, atender clientes, publicar contenido y mantener toda la información organizada."
      />

      <Reveal className="mt-12">
        <div className="card p-6 sm:p-8 lg:p-10">
          <p className="max-w-3xl text-base leading-relaxed text-ink-soft sm:text-lg">
            La primera versión está siendo probada con negocios reales para descubrir qué
            herramientas generan más valor. La barbería de la demostración es el primer caso con el
            que estamos validando la plataforma.
          </p>

          <div className="mt-8 border-t border-line pt-6">
            <p className="text-xs font-semibold uppercase tracking-wide text-ink-muted">
              Pensado para pequeños negocios como
            </p>
            <ul className="mt-4 flex flex-wrap gap-2">
              {businessTypes
                .filter((type) => type !== 'Otro')
                .map((type) => (
                  <li
                    key={type}
                    className="rounded-full border border-line bg-surface-panel px-3.5 py-2 text-sm text-ink-soft"
                  >
                    {type}
                  </li>
                ))}
              <li className="rounded-full border border-dashed border-line-strong bg-surface-soft px-3.5 py-2 text-sm text-ink-muted">
                y más
              </li>
            </ul>
          </div>
        </div>
      </Reveal>
    </Section>
  )
}

/** Etapa actual del producto y cómo participar. */
export function PilotProgram() {
  return (
    <Section id="piloto" tone="soft">
      <Reveal>
        <div className="card relative overflow-hidden p-6 sm:p-10 lg:p-12">
          <div aria-hidden="true" className="canvas absolute inset-0 -z-10 opacity-70" />

          <div className="grid items-start gap-10 lg:grid-cols-[minmax(0,1fr)_minmax(0,340px)] lg:gap-14">
            <div>
              <p className="eyebrow border-warn-500/30 bg-warn-500/10 text-warn-500">
                🚀 Programa piloto
              </p>

              <h2 className="mt-5 text-balance text-3xl font-extrabold leading-tight tracking-tight sm:text-4xl">
                Estamos construyendo KNO con negocios reales.
              </h2>

              <p className="mt-5 max-w-xl leading-relaxed text-ink-soft">
                KNO se encuentra actualmente en etapa piloto. Estamos trabajando con pequeños
                negocios para probar la plataforma en situaciones reales y descubrir qué
                herramientas realmente les ayudan en su día a día.
              </p>

              <p className="mt-4 max-w-xl leading-relaxed text-ink-soft">
                Durante esta etapa, algunos negocios pueden probar KNO sin costo a cambio de
                compartir su experiencia y ayudarnos a mejorar el producto.
              </p>

              <div className="mt-8 flex flex-col gap-3 sm:flex-row">
                <Button size="lg" onClick={() => requestDemo()} className="w-full sm:w-auto">
                  Quiero probar KNO
                </Button>
                <LinkButton
                  href={whatsappLink(
                    'Hola, vi la página de KNO y me interesa participar en el programa piloto.',
                  )}
                  external
                  variant="whatsapp"
                  size="lg"
                  className="w-full sm:w-auto"
                >
                  <WhatsAppIcon />
                  Hablar por WhatsApp
                </LinkButton>
              </div>
            </div>

            {/* Qué implica participar, en pasos cortos. */}
            <ul className="space-y-3">
              {[
                {
                  icon: '💬',
                  title: 'Platicamos de tu negocio',
                  text: 'Vemos cómo trabajas hoy y qué te quita más tiempo.',
                },
                {
                  icon: '🛠️',
                  title: 'Configuramos KNO contigo',
                  text: 'Con tus servicios, tus horarios y tus datos reales.',
                },
                {
                  icon: '📝',
                  title: 'Nos cuentas qué funciona',
                  text: 'Tu experiencia decide qué construimos después.',
                },
              ].map((step) => (
                <li key={step.title} className="flex gap-3 rounded-xl border border-line bg-surface-panel p-4">
                  <span
                    aria-hidden="true"
                    className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-lg bg-surface-sunken text-base"
                  >
                    {step.icon}
                  </span>
                  <span className="min-w-0">
                    <span className="block text-sm font-bold tracking-tight">{step.title}</span>
                    <span className="mt-0.5 block text-sm leading-relaxed text-ink-soft">
                      {step.text}
                    </span>
                  </span>
                </li>
              ))}
            </ul>
          </div>
        </div>
      </Reveal>
    </Section>
  )
}
