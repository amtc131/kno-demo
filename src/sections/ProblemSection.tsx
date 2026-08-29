import { Reveal, Section, SectionHeader } from '@/components/Section'
import { problems } from '@/data/content'

export function ProblemSection() {
  return (
    <Section id="problema" tone="soft">
      <SectionHeader
        eyebrow="El día a día"
        title="Administrar un negocio no debería quitarte todo el día."
        subtitle="Estas son las cosas que más tiempo le quitan a los negocios locales."
      />

      <ul className="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {problems.map((problem, index) => (
          <li key={problem.title} className={index === 0 ? 'sm:col-span-2 lg:col-span-1' : ''}>
            <Reveal delay={index * 70} className="h-full">
              <article className="card card-hover h-full p-6">
                <div
                  aria-hidden="true"
                  className="mb-4 flex h-11 w-11 items-center justify-center rounded-xl bg-surface-panel text-xl shadow-ring"
                >
                  {problem.icon}
                </div>
                <h3 className="text-lg font-bold tracking-tight">{problem.title}</h3>
                <p className="mt-2 text-sm leading-relaxed text-ink-soft">{problem.description}</p>
              </article>
            </Reveal>
          </li>
        ))}
      </ul>
    </Section>
  )
}
