import { useEffect, useRef, useState } from 'react'
import { Button } from '@/components/Button'
import { ChatBubble, TypingBubble } from '@/components/ChatBubble'
import { Modal } from '@/components/Modal'
import { Badge } from '@/components/ui/Badge'
import { PhoneFrame } from '@/components/PhoneFrame'
import { Reveal, Section, SectionHeader } from '@/components/Section'
import { chatFull, chatPreview } from '@/data/demo'
import { useChatPlayback } from '@/hooks/useChatPlayback'
import { useInView } from '@/hooks/useInView'

/** Lista de mensajes que se autodesplaza conforme llegan respuestas. */
function ChatThread({
  messages,
  typing,
  className,
}: {
  messages: typeof chatPreview
  typing: boolean
  className?: string
}) {
  const scrollRef = useRef<HTMLDivElement>(null)

  // Se desplaza únicamente el contenedor del chat. Usar scrollIntoView aquí
  // arrastraría también el scroll de la página.
  useEffect(() => {
    const node = scrollRef.current
    if (!node) return
    node.scrollTo({ top: node.scrollHeight, behavior: 'smooth' })
  }, [messages.length, typing])

  return (
    <div ref={scrollRef} className={className}>
      <div className="flex flex-col gap-2 p-3">
        {messages.map((message, index) => (
          <ChatBubble key={index} message={message} />
        ))}
        {typing && <TypingBubble />}
      </div>
    </div>
  )
}

export function WhatsAppDemo() {
  const [modalOpen, setModalOpen] = useState(false)
  const { ref, inView } = useInView<HTMLDivElement>({ threshold: 0.25 })

  const preview = useChatPlayback(chatPreview, inView)
  const full = useChatPlayback(chatFull, modalOpen)

  return (
    <Section id="demo" tone="soft">
      <SectionHeader
        eyebrow="Demostración"
        title="Así podría atender tu negocio a tus clientes."
        subtitle="Una conversación de ejemplo: el cliente pregunta, el asistente responde con tus precios y horarios, y la cita queda registrada."
      />

      <div className="mt-12 grid items-center gap-10 lg:grid-cols-2 lg:gap-16">
        <div ref={ref} className="order-2 lg:order-1">
          <PhoneFrame title="Barbería El Primo" subtitle="en línea">
            <ChatThread
              messages={preview.visible}
              typing={preview.typing}
              className="scrollbar-slim h-[420px] overflow-y-auto"
            />
            {/* Barra de entrada decorativa: la demo no envía mensajes reales. */}
            <div className="flex items-center gap-2 border-t border-line bg-surface-soft px-3 py-2.5">
              <span className="flex-1 rounded-full bg-surface-panel px-3 py-2 text-xs text-ink-muted">
                Escribe un mensaje…
              </span>
              <span
                aria-hidden="true"
                className="flex h-8 w-8 items-center justify-center rounded-full bg-mint-500 text-surface"
              >
                <svg viewBox="0 0 24 24" className="h-4 w-4" fill="currentColor">
                  <path d="M3 20.5L21 12 3 3.5 3 10l12 2-12 2z" />
                </svg>
              </span>
            </div>
          </PhoneFrame>

          <div className="mt-6 flex flex-col items-center gap-3 sm:flex-row sm:justify-center">
            <Button size="lg" onClick={() => setModalOpen(true)} className="w-full sm:w-auto">
              Ver conversación completa
            </Button>
            <Button
              variant="secondary"
              size="lg"
              onClick={preview.replay}
              className="w-full sm:w-auto"
            >
              Repetir
            </Button>
          </div>
        </div>

        <div className="order-1 space-y-4 lg:order-2">
          {[
            {
              icon: '⚡',
              title: 'Responde al momento',
              text: 'Aunque estés atendiendo a alguien más, el cliente recibe respuesta con tus precios y horarios reales.',
            },
            {
              icon: '📅',
              title: 'Aparta la cita en la misma plática',
              text: 'El cliente elige horario y queda registrado en tu agenda. Sin apuntar en papel.',
            },
            {
              icon: '🔔',
              title: 'Recordatorio automático',
              text: 'Enviar un recordatorio antes de la cita para que menos clientes falten.',
              soon: true,
            },
            {
              icon: '✋',
              title: 'Tú tienes la última palabra',
              text: 'Puedes tomar la conversación en cualquier momento y responder tú mismo.',
            },
          ].map((item, index) => (
            <Reveal key={item.title} delay={index * 80}>
              <article className="card card-hover flex gap-4 p-5">
                <span
                  aria-hidden="true"
                  className="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-xl bg-mint-50 text-lg"
                >
                  {item.icon}
                </span>
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-2">
                    <h3 className="font-bold tracking-tight">{item.title}</h3>
                    {item.soon && <Badge tone="accent">🔒 Próximamente</Badge>}
                  </div>
                  <p className="mt-1 text-sm leading-relaxed text-ink-soft">{item.text}</p>
                </div>
              </article>
            </Reveal>
          ))}

          <p className="rounded-xl border border-warn-500/30 bg-warn-50 px-4 py-3 text-xs leading-relaxed text-warn-500">
            <strong>Simulación.</strong> La atención automática por WhatsApp todavía no está
            disponible: depende de los requisitos de la plataforma y es parte de lo que estamos
            construyendo durante la etapa piloto.
          </p>
        </div>
      </div>

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title="Conversación completa">
        <div className="bg-surface">
          <ChatThread
            messages={full.visible}
            typing={full.typing}
            className="scrollbar-slim max-h-[60vh] min-h-[380px] overflow-y-auto"
          />
        </div>
        <div className="flex flex-col gap-2 border-t border-line bg-surface-panel p-4 sm:flex-row">
          <Button variant="secondary" onClick={full.replay} className="w-full sm:w-auto">
            Repetir conversación
          </Button>
          <Button onClick={() => setModalOpen(false)} className="w-full sm:flex-1">
            Entendido
          </Button>
        </div>
      </Modal>
    </Section>
  )
}
