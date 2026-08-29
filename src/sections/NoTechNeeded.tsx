import { Check } from '@/components/Check'
import { Reveal, Section } from '@/components/Section'
import { Button, LinkButton } from '@/components/Button'
import { WhatsAppIcon } from '@/components/icons'
import { includedSupport } from '@/data/content'
import { requestDemo } from '@/lib/demoRequest'
import { whatsappLink } from '@/lib/site'

export function NoTechNeeded() {
  return (
    <Section id="acompanamiento">
      <Reveal>
        <div className="overflow-hidden rounded-3xl bg-surface-panel px-6 py-12 text-ink sm:px-10 sm:py-14 lg:px-14">
          <div className="grid items-center gap-10 lg:grid-cols-2 lg:gap-14">
            <div>
              <p className="inline-flex items-center gap-2 rounded-full border border-line bg-surface-sunken px-3 py-1 text-xs font-semibold uppercase tracking-wide text-ink-soft">
                Acompañamiento
              </p>
              <h2 className="mt-5 text-balance text-3xl font-extrabold leading-tight tracking-tight sm:text-4xl">
                Tú encárgate de tu negocio. Nosotros nos encargamos de la tecnología.
              </h2>
              <p className="mt-5 max-w-xl leading-relaxed text-ink-soft">
                No necesitas aprender programación, marketing ni herramientas complicadas. Te
                ayudamos a poner todo en funcionamiento y te acompañamos durante el proceso.
              </p>

              <div className="mt-8 flex flex-col gap-3 sm:flex-row">
                <Button size="lg" onClick={() => requestDemo()} className="w-full sm:w-auto">
                  Solicitar demostración
                </Button>
                <LinkButton
                  href={whatsappLink()}
                  external
                  variant="secondary"
                  size="lg"
                  className="w-full border-line-strong bg-surface-sunken text-ink hover:border-line-strong hover:bg-surface-raised hover:text-ink sm:w-auto"
                >
                  <WhatsAppIcon />
                  Hablar por WhatsApp
                </LinkButton>
              </div>
            </div>

            <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-1">
              {includedSupport.map((item) => (
                <li
                  key={item}
                  className="flex items-center gap-3 rounded-2xl border border-line bg-surface-panel/[0.06] px-5 py-4 transition hover:border-line-strong hover:bg-surface-sunken"
                >
                  <Check className="text-mint-500" />
                  <span className="font-semibold">{item}</span>
                </li>
              ))}
            </ul>
          </div>
        </div>
      </Reveal>
    </Section>
  )
}
