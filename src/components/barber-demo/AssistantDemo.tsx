import { useCallback, useEffect, useRef, useState, type FormEvent } from 'react'
import { Button } from '@/components/Button'
import { ChatBubble, TypingBubble } from '@/components/ChatBubble'
import { PhoneFrame } from '@/components/PhoneFrame'
import type { ChatMessage } from '@/data/demo'
import { useBusiness } from '@/domain/business/BusinessContext'
import { answerQuestion } from '@/lib/assistantBrain'
import { useBarberDemo } from '@/components/barber-demo/DemoState'
import { fieldClass } from '@/lib/formStyles'

type Step = 'charlando' | 'horarios' | 'datos' | 'confirmado'

function now(): string {
  return new Date().toLocaleTimeString('es-MX', { hour: 'numeric', minute: '2-digit' })
}

export function AssistantDemo() {
  const business = useBusiness()
  const { registerAttention, serviceById } = useBarberDemo()

  const { greeting: assistantGreeting, suggestions: assistantSuggestions } = business.assistant
  const { availableSlots } = business.booking

  /*
   * Servicio que se agenda desde el chat: el destacado del negocio y, si no
   * tiene ninguno, el primero de su catálogo. Nunca un id fijo, que solo
   * existiría para un negocio.
   */
  const defaultServiceId = business.promotions.featured?.serviceId ?? business.services[0].id
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [typing, setTyping] = useState(false)
  const [step, setStep] = useState<Step>('charlando')
  const [showSlots, setShowSlots] = useState(false)
  const [slot, setSlot] = useState('')
  const [input, setInput] = useState('')
  const [form, setForm] = useState({ nombre: '', telefono: '' })

  const timers = useRef<number[]>([])
  const scrollRef = useRef<HTMLDivElement>(null)

  const clearTimers = () => {
    timers.current.forEach(window.clearTimeout)
    timers.current = []
  }

  useEffect(() => clearTimers, [])

  // El chat se desplaza solo dentro de su contenedor, nunca la página.
  useEffect(() => {
    const node = scrollRef.current
    if (!node) return
    node.scrollTo({ top: node.scrollHeight, behavior: 'smooth' })
  }, [messages.length, typing, step, showSlots])

  const replyAsAssistant = useCallback((lines: string[], after: () => void = () => {}) => {
    setTyping(true)
    const timer = window.setTimeout(() => {
      setTyping(false)
      setMessages((current) => [...current, { from: 'asistente', lines, time: now() }])
      after()
    }, 800)
    timers.current.push(timer)
  }, [])

  const addCustomer = useCallback((text: string) => {
    setMessages((current) => [...current, { from: 'cliente', lines: [text], time: now() }])
  }, [])

  const start = useCallback(() => {
    clearTimers()
    setMessages([])
    setTyping(false)
    setStep('charlando')
    setShowSlots(false)
    setSlot('')
    setInput('')
    setForm({ nombre: '', telefono: '' })

    const timer = window.setTimeout(() => replyAsAssistant([...assistantGreeting]), 400)
    timers.current.push(timer)
  }, [replyAsAssistant, assistantGreeting])

  useEffect(() => {
    start()
    // Solo al montar; se reinicia con el botón "Empezar de nuevo".
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  /** Envía una pregunta al asistente y muestra su respuesta. */
  const ask = (question: string) => {
    const text = question.trim()
    if (!text || typing) return

    setInput('')
    setShowSlots(false)
    addCustomer(text)

    const answer = answerQuestion(text, business)
    replyAsAssistant(answer.lines, () => {
      if (answer.offersSlots) {
        setStep('horarios')
        setShowSlots(true)
      }
    })
  }

  const handlePickSlot = (picked: string) => {
    setSlot(picked)
    setShowSlots(false)
    addCustomer(picked)
    replyAsAssistant(
      ['Perfecto. Para reservar tu cita necesito algunos datos.', '', 'El teléfono es opcional.'],
      () => setStep('datos'),
    )
  }

  const handleConfirm = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const service = serviceById(defaultServiceId)

    addCustomer(form.telefono ? `${form.nombre} · ${form.telefono}` : form.nombre)

    // La cita entra en la agenda compartida: aparece en Agenda y en el dashboard.
    registerAttention({
      name: form.nombre,
      phone: form.telefono.trim() || undefined,
      serviceId: defaultServiceId,
      kind: 'cita',
    })

    replyAsAssistant(
      [
        '✅ ¡Cita registrada!',
        '',
        business.name,
        '',
        `Servicio: ${service.name}`,
        'Fecha: Hoy',
        `Hora: ${slot}`,
        '',
        'Te esperamos. ✂️',
      ],
      () => setStep('confirmado'),
    )
  }

  const idle = !typing
  const showForm = idle && step === 'datos'
  const showSlotButtons = idle && showSlots && step === 'horarios'

  return (
    <div className="grid gap-8 lg:grid-cols-[minmax(0,380px)_minmax(0,1fr)] lg:gap-12">
      <div className="min-w-0">
        <PhoneFrame title={business.name} subtitle="en línea">
          <div ref={scrollRef} className="scrollbar-slim h-[420px] overflow-y-auto">
            <div className="flex flex-col gap-2 p-3">
              {messages.map((message, index) => (
                <ChatBubble key={index} message={message} business={business.name} />
              ))}
              {typing && <TypingBubble />}

              {showSlotButtons && (
                <div className="animate-pop-in grid grid-cols-3 gap-2 pt-1">
                  {availableSlots.map((option) => (
                    <button
                      key={option}
                      type="button"
                      onClick={() => handlePickSlot(option)}
                      className="min-h-[44px] rounded-lg border border-brand-500/40 bg-surface-panel px-2 text-sm font-bold text-brand-500 transition duration-150 hover:bg-brand-500/10"
                    >
                      {option}
                    </button>
                  ))}
                </div>
              )}

              {showForm && (
                <form
                  onSubmit={handleConfirm}
                  className="animate-pop-in space-y-2 rounded-2xl bg-surface-panel p-3 shadow-sm"
                >
                  <div>
                    <label htmlFor="chat-nombre" className="mb-1 block text-xs font-semibold">
                      Nombre
                    </label>
                    <input
                      id="chat-nombre"
                      type="text"
                      required
                      value={form.nombre}
                      onChange={(event) => setForm({ ...form, nombre: event.target.value })}
                      className={`${fieldClass} min-h-[42px] text-sm`}
                      placeholder="Tu nombre"
                    />
                  </div>
                  <div>
                    <label htmlFor="chat-telefono" className="mb-1 block text-xs font-semibold">
                      Teléfono <span className="font-normal text-ink-muted">(opcional)</span>
                    </label>
                    <input
                      id="chat-telefono"
                      type="tel"
                      inputMode="tel"
                      value={form.telefono}
                      onChange={(event) => setForm({ ...form, telefono: event.target.value })}
                      className={`${fieldClass} min-h-[42px] text-sm`}
                      placeholder="Puedes dejarlo vacío"
                    />
                  </div>
                  <Button type="submit" className="w-full">
                    Confirmar cita
                  </Button>
                </form>
              )}
            </div>
          </div>

          {/* Entrada real: puedes escribirle cualquier pregunta. */}
          <form
            onSubmit={(event) => {
              event.preventDefault()
              ask(input)
            }}
            className="flex items-center gap-2 border-t border-line bg-surface-soft px-3 py-2.5"
          >
            <label htmlFor="chat-entrada" className="sr-only">
              Escribe tu pregunta al asistente
            </label>
            <input
              id="chat-entrada"
              type="text"
              value={input}
              onChange={(event) => setInput(event.target.value)}
              placeholder="Escribe una pregunta…"
              className="min-h-[44px] w-full min-w-0 flex-1 rounded-full border-0 bg-surface-panel px-4 text-sm outline-none placeholder:text-ink-muted sm:min-h-[40px]"
            />
            <button
              type="submit"
              disabled={!input.trim() || typing}
              aria-label="Enviar pregunta"
              className="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-lg bg-brand-500 text-surface transition duration-150 hover:bg-brand-600 disabled:opacity-40 sm:h-10 sm:w-10"
            >
              <svg viewBox="0 0 24 24" className="h-4 w-4" fill="currentColor" aria-hidden="true">
                <path d="M3 20.5L21 12 3 3.5 3 10l12 2-12 2z" />
              </svg>
            </button>
          </form>
        </PhoneFrame>

        <div className="mt-5 flex justify-center">
          <Button variant="secondary" onClick={start} className="w-full sm:w-auto">
            Empezar de nuevo
          </Button>
        </div>
      </div>

      <div className="space-y-4">
        <section className="card p-5">
          <h3 className="font-bold tracking-tight">Pruébalo</h3>
          <p className="mt-1 text-sm leading-relaxed text-ink-soft">
            Escribe tu propia pregunta o toca una de estas:
          </p>
          <div className="mt-3 flex flex-wrap gap-2">
            {assistantSuggestions.map((suggestion) => (
              <button
                key={suggestion}
                type="button"
                onClick={() => ask(suggestion)}
                disabled={typing}
                className="min-h-[44px] rounded-full border border-line-strong bg-surface-panel px-4 text-sm font-medium text-ink-soft transition hover:border-brand-300 hover:bg-brand-50 hover:text-brand-700 disabled:opacity-50 sm:min-h-[40px]"
              >
                {suggestion}
              </button>
            ))}
          </div>
        </section>

        {step === 'confirmado' && (
          <div className="animate-pop-in rounded-2xl border border-mint-500/40 bg-mint-50 p-5">
            <h3 className="font-bold text-mint-700">✅ La cita ya está en la agenda</h3>
            <p className="mt-1 text-sm leading-relaxed text-mint-700/80">
              Abre <strong>📅 Agenda</strong> o <strong>📊 Dashboard</strong> y la verás registrada.
            </p>
          </div>
        )}

        <article className="card p-5">
          <h3 className="font-bold tracking-tight">Solo contesta lo que el negocio ya definió</h3>
          <p className="mt-2 text-sm leading-relaxed text-ink-soft">
            El asistente responde con tus servicios, precios, horarios, ubicación y disponibilidad.
            Nada más. Si le preguntan algo que no está registrado, contesta:
          </p>
          <p className="mt-3 rounded-xl bg-surface-sunken px-4 py-3 text-sm italic leading-relaxed text-ink-soft">
            «{business.assistant.fallback}»
          </p>
          <p className="mt-3 text-sm leading-relaxed text-ink-soft">
            Así no inventa precios ni promete horarios que no existen.
          </p>
        </article>

        <p className="rounded-xl border border-warn-500/30 bg-warn-50 px-4 py-3 text-xs leading-relaxed text-warn-500">
          <strong>Simulación.</strong> No hay conexión con WhatsApp ni con ningún servicio de IA:
          las respuestas salen de las reglas y los datos de tu negocio.
        </p>
      </div>
    </div>
  )
}
