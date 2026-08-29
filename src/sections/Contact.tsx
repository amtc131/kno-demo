import { useEffect, useState, type FormEvent } from 'react'
import { Button, LinkButton } from '@/components/Button'
import { WhatsAppIcon } from '@/components/icons'
import { Reveal, Section } from '@/components/Section'
import { businessTypes } from '@/data/content'
import { plans, type PlanId } from '@/data/plans'
import { DEMO_REQUEST_EVENT, type DemoRequestDetail } from '@/lib/demoRequest'
import { fieldClass, labelClass } from '@/lib/formStyles'
import { site, whatsappLink } from '@/lib/site'

interface FormValues {
  nombre: string
  negocio: string
  tipo: string
  whatsapp: string
  plan: PlanId | ''
  mensaje: string
}

const emptyForm: FormValues = {
  nombre: '',
  negocio: '',
  tipo: '',
  whatsapp: '',
  plan: '',
  mensaje: '',
}


function Label({ htmlFor, children }: { htmlFor: string; children: string }) {
  return (
    <label htmlFor={htmlFor} className={labelClass}>
      {children}
    </label>
  )
}

/** Sección de CTA final + formulario. Hoy solo muestra confirmación visual. */
export function Contact() {
  const [values, setValues] = useState<FormValues>(emptyForm)
  const [sent, setSent] = useState(false)

  // Los botones "Quiero probar KNO" de toda la página avisan por este evento
  // y, si venían de una tarjeta de plan, lo dejan preseleccionado.
  useEffect(() => {
    const onRequest = (event: Event) => {
      const detail = (event as CustomEvent<DemoRequestDetail>).detail
      setSent(false)
      if (detail?.plan) {
        setValues((current) => ({ ...current, plan: detail.plan as PlanId }))
      }
    }

    window.addEventListener(DEMO_REQUEST_EVENT, onRequest)
    return () => window.removeEventListener(DEMO_REQUEST_EVENT, onRequest)
  }, [])

  const update = (field: keyof FormValues) => (
    event: React.ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>,
  ) => setValues((current) => ({ ...current, [field]: event.target.value }))

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    // TODO: enviar a la API cuando exista backend. Por ahora es una demostración.
    setSent(true)
  }

  return (
    <Section id="contacto">
      <Reveal>
        <div className="rounded-3xl border border-brand-100 bg-brand-50/60 p-6 sm:p-10 lg:p-14">
          <div className="grid gap-10 lg:grid-cols-2 lg:gap-14">
            {/* CTA final */}
            <div className="lg:pt-4">
              <p className="eyebrow border-warn-500/30 bg-warn-500/10 text-warn-500">
                🚀 Programa piloto
              </p>
              <h2 className="mt-5 text-balance text-3xl font-extrabold leading-tight tracking-tight sm:text-4xl">
                ¿Quieres probar KNO en tu negocio?
              </h2>
              <p className="mt-4 max-w-lg leading-relaxed text-ink-soft">
                Cuéntanos cómo trabajas y lo vemos juntos: configuramos KNO con tus servicios, tus
                horarios y tus datos reales. Sin compromiso.
              </p>

              <div className="mt-8 flex flex-col gap-3 sm:flex-row">
                <Button
                  size="lg"
                  onClick={() => document.getElementById('nombre')?.focus()}
                  className="w-full sm:w-auto"
                >
                  Quiero probar KNO
                </Button>
                <LinkButton
                  href={whatsappLink()}
                  external
                  variant="whatsapp"
                  size="lg"
                  className="w-full sm:w-auto"
                >
                  <WhatsAppIcon />
                  Hablar por WhatsApp
                </LinkButton>
              </div>

              <ul className="mt-8 space-y-2 text-sm text-ink-soft">
                <li>· Te respondemos el mismo día.</li>
                <li>· Durante el piloto no hay ningún costo.</li>
                <li>· Sin permanencia ni compromisos.</li>
              </ul>
            </div>

            {/* Formulario */}
            <div className="card p-6 sm:p-7">
              {sent ? (
                <div className="animate-pop-in flex min-h-[420px] flex-col items-center justify-center text-center">
                  <span
                    aria-hidden="true"
                    className="flex h-16 w-16 items-center justify-center rounded-2xl bg-mint-50 text-3xl"
                  >
                    ✅
                  </span>
                  <h3 className="mt-5 text-xl font-bold tracking-tight">¡Gracias, {values.nombre || 'qué gusto'}!</h3>
                  <p className="mt-2 max-w-xs text-sm leading-relaxed text-ink-soft">
                    Recibimos tu solicitud. Te contactamos por WhatsApp para agendar tu
                    demostración.
                  </p>
                  <p className="mt-4 rounded-lg bg-warn-50 px-3 py-2 text-xs text-warn-500">
                    Demostración: el formulario todavía no envía datos a un servidor.
                  </p>
                  <div className="mt-6 flex flex-col gap-3 sm:flex-row">
                    <LinkButton href={whatsappLink()} external variant="whatsapp">
                      <WhatsAppIcon />
                      Escribir ahora
                    </LinkButton>
                    <Button
                      variant="secondary"
                      onClick={() => {
                        setValues(emptyForm)
                        setSent(false)
                      }}
                    >
                      Enviar otra solicitud
                    </Button>
                  </div>
                </div>
              ) : (
                <form onSubmit={handleSubmit} noValidate={false} className="space-y-4">
                  <h3 className="text-lg font-bold tracking-tight">Cuéntanos de tu negocio</h3>

                  <div>
                    <Label htmlFor="nombre">Nombre</Label>
                    <input
                      id="nombre"
                      name="nombre"
                      type="text"
                      required
                      autoComplete="name"
                      placeholder="Tu nombre"
                      value={values.nombre}
                      onChange={update('nombre')}
                      className={fieldClass}
                    />
                  </div>

                  <div>
                    <Label htmlFor="negocio">Nombre del negocio</Label>
                    <input
                      id="negocio"
                      name="negocio"
                      type="text"
                      required
                      autoComplete="organization"
                      placeholder="Ej. Barbería El Primo"
                      value={values.negocio}
                      onChange={update('negocio')}
                      className={fieldClass}
                    />
                  </div>

                  <div className="grid gap-4 sm:grid-cols-2">
                    <div>
                      <Label htmlFor="tipo">Tipo de negocio</Label>
                      <select
                        id="tipo"
                        name="tipo"
                        required
                        value={values.tipo}
                        onChange={update('tipo')}
                        className={fieldClass}
                      >
                        <option value="" disabled>
                          Selecciona…
                        </option>
                        {businessTypes.map((type) => (
                          <option key={type} value={type}>
                            {type}
                          </option>
                        ))}
                      </select>
                    </div>

                    <div>
                      <Label htmlFor="whatsapp">WhatsApp</Label>
                      <input
                        id="whatsapp"
                        name="whatsapp"
                        type="tel"
                        required
                        inputMode="tel"
                        autoComplete="tel"
                        placeholder="10 dígitos"
                        value={values.whatsapp}
                        onChange={update('whatsapp')}
                        className={fieldClass}
                      />
                    </div>
                  </div>

                  <div>
                    <Label htmlFor="plan">¿Qué te interesa? (opcional)</Label>
                    <select
                      id="plan"
                      name="plan"
                      value={values.plan}
                      onChange={update('plan')}
                      className={fieldClass}
                    >
                      <option value="">Todavía no lo sé</option>
                      {/* Interés, no contratación: durante el piloto no se vende ningún nivel. */}
                      {plans.map((plan) => (
                        <option key={plan.id} value={plan.id}>
                          {plan.name}
                        </option>
                      ))}
                    </select>
                  </div>

                  <div>
                    <Label htmlFor="mensaje">Mensaje</Label>
                    <textarea
                      id="mensaje"
                      name="mensaje"
                      rows={3}
                      placeholder="¿Qué te gustaría resolver en tu negocio?"
                      value={values.mensaje}
                      onChange={update('mensaje')}
                      className={`${fieldClass} min-h-[96px] resize-y py-3`}
                    />
                  </div>

                  <Button type="submit" size="lg" className="w-full">
                    Quiero probar KNO
                  </Button>

                  <p className="text-center text-xs leading-relaxed text-ink-muted">
                    Al enviar aceptas que te contactemos por WhatsApp. No compartimos tus datos con
                    nadie más. Escríbenos también a{' '}
                    <a
                      href={`mailto:${site.email}`}
                      className="font-medium text-brand-700 underline underline-offset-2"
                    >
                      {site.email}
                    </a>
                    .
                  </p>
                </form>
              )}
            </div>
          </div>
        </div>
      </Reveal>
    </Section>
  )
}

