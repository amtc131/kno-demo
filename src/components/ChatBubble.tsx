import type { ChatMessage } from '@/data/demo'
import { cn } from '@/lib/cn'

interface ChatBubbleProps {
  message: ChatMessage
  /** Negocio que firma la respuesta. Por defecto, el ejemplo de la landing. */
  business?: string
}

export function ChatBubble({ message, business = 'Barbería El Primo' }: ChatBubbleProps) {
  const isClient = message.from === 'cliente'

  return (
    <div className={cn('flex w-full', isClient ? 'justify-end' : 'justify-start')}>
      <div
        className={cn(
          'animate-pop-in max-w-[85%] rounded-lg px-3.5 py-2.5 text-[13px] leading-relaxed',
          isClient
            ? 'rounded-br-sm bg-surface-raised text-ink'
            : 'rounded-bl-sm border border-line bg-surface-panel text-ink',
        )}
      >
        {!isClient && (
          <p className="mb-1 text-[11px] font-bold text-brand-500">Asistente · {business}</p>
        )}
        {message.lines.map((line, index) =>
          line === '' ? (
            <span key={index} className="block h-2" aria-hidden="true" />
          ) : (
            <span key={index} className="block whitespace-pre-wrap break-words">
              {line}
            </span>
          ),
        )}
        <span className="mt-1 block text-right text-[10px] text-ink-muted">{message.time}</span>
      </div>
    </div>
  )
}

/** Indicador de "escribiendo…" mientras aparece la siguiente respuesta. */
export function TypingBubble() {
  return (
    <div className="flex justify-start">
      <div className="flex items-center gap-1 rounded-lg rounded-bl-sm border border-line bg-surface-panel px-4 py-3">
        {[0, 1, 2].map((dot) => (
          <span
            key={dot}
            className="h-1.5 w-1.5 animate-blink rounded-full bg-ink-muted"
            style={{ animationDelay: `${dot * 180}ms` }}
          />
        ))}
        <span className="sr-only">El asistente está escribiendo</span>
      </div>
    </div>
  )
}
