import { FeatureCard } from '@/components/FeatureCard'
import { Reveal, Section, SectionHeader } from '@/components/Section'
import { services } from '@/data/content'

/** Sección "Servicios": el catálogo completo de lo que incluye la plataforma. */
export function ServicesSection() {
  return (
    <Section id="servicios" tone="soft">
      <SectionHeader
        eyebrow="Servicios"
        title="Todo lo que necesitas para llevar tu negocio al siguiente nivel."
        subtitle="Elige solo lo que te sirva hoy. Lo que aparece como próximamente todavía está en desarrollo: no lo ofrecemos como algo disponible."
      />

      <ul className="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {services.map((service, index) => (
          <li key={service.title}>
            <Reveal delay={index * 50} className="h-full">
              <FeatureCard {...service} />
            </Reveal>
          </li>
        ))}
      </ul>
    </Section>
  )
}
