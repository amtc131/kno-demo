import { useState } from 'react'
import { Reveal, Section, SectionHeader } from '@/components/Section'
import { ChevronIcon } from '@/components/icons'
import { faqs } from '@/data/content'
import { cn } from '@/lib/cn'

function FaqItem({
  question,
  answer,
  open,
  onToggle,
  id,
}: {
  question: string
  answer: string
  open: boolean
  onToggle: () => void
  id: string
}) {
  return (
    <div className={cn('card overflow-hidden transition', open && 'border-brand-200')}>
      <h3>
        <button
          type="button"
          onClick={onToggle}
          aria-expanded={open}
          aria-controls={`${id}-panel`}
          id={`${id}-boton`}
          className="flex w-full items-center justify-between gap-4 px-5 py-4 text-left transition hover:bg-surface-soft sm:px-6 sm:py-5"
        >
          <span className="text-base font-bold tracking-tight">{question}</span>
          <ChevronIcon
            className={cn(
              'flex-shrink-0 text-ink-muted transition-transform duration-300',
              open && 'rotate-180 text-brand-600',
            )}
          />
        </button>
      </h3>

      {/* Se mantiene en el DOM con altura animada: el contenido queda indexable. */}
      <div
        id={`${id}-panel`}
        role="region"
        aria-labelledby={`${id}-boton`}
        hidden={!open}
        className="animate-fade-up px-5 pb-5 sm:px-6 sm:pb-6"
      >
        <p className="text-sm leading-relaxed text-ink-soft">{answer}</p>
      </div>
    </div>
  )
}

export function FAQ() {
  const [openIndex, setOpenIndex] = useState<number | null>(0)

  return (
    <Section id="preguntas" tone="soft">
      <SectionHeader
        eyebrow="Preguntas frecuentes"
        title="Lo que suelen preguntarnos."
        subtitle="Si tienes otra duda, escríbenos por WhatsApp y con gusto te explicamos."
      />

      <div className="mx-auto mt-12 max-w-3xl space-y-3">
        {faqs.map((faq, index) => (
          <Reveal key={faq.question} delay={index * 50}>
            <FaqItem
              id={`faq-${index}`}
              question={faq.question}
              answer={faq.answer}
              open={openIndex === index}
              onToggle={() => setOpenIndex(openIndex === index ? null : index)}
            />
          </Reveal>
        ))}
      </div>
    </Section>
  )
}
