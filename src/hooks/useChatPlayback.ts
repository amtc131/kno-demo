import { useCallback, useEffect, useRef, useState } from 'react'
import type { ChatMessage } from '@/data/demo'

const prefersReducedMotion = () =>
  typeof window !== 'undefined' &&
  window.matchMedia('(prefers-reduced-motion: reduce)').matches

interface Playback {
  visible: ChatMessage[]
  typing: boolean
  /** Vuelve a reproducir la conversación desde el inicio. */
  replay: () => void
  finished: boolean
}

/**
 * Reproduce una conversación mensaje por mensaje, mostrando "escribiendo…"
 * antes de cada respuesta del asistente.
 */
export function useChatPlayback(messages: ChatMessage[], active: boolean): Playback {
  const [count, setCount] = useState(0)
  const [typing, setTyping] = useState(false)
  // Cambiar el runId reinicia el efecto y por lo tanto la reproducción.
  const [runId, setRunId] = useState(0)
  const timers = useRef<number[]>([])

  useEffect(() => {
    if (!active) return

    const scheduled: number[] = []
    timers.current = scheduled

    setCount(0)
    setTyping(false)

    if (prefersReducedMotion()) {
      setCount(messages.length)
      return
    }

    let elapsed = 400

    messages.forEach((message, index) => {
      if (message.from === 'asistente') {
        // Las respuestas del asistente van precedidas del indicador de escritura.
        const typingStart = elapsed
        // Los mensajes largos "tardan" un poco más en escribirse.
        const typingDuration = Math.min(500 + message.lines.join(' ').length * 8, 1500)

        scheduled.push(window.setTimeout(() => setTyping(true), typingStart))
        elapsed += typingDuration

        scheduled.push(
          window.setTimeout(() => {
            setTyping(false)
            setCount(index + 1)
          }, elapsed),
        )
        elapsed += 500
      } else {
        scheduled.push(window.setTimeout(() => setCount(index + 1), elapsed))
        elapsed += 900
      }
    })

    return () => scheduled.forEach(window.clearTimeout)
  }, [messages, active, runId])

  const replay = useCallback(() => {
    timers.current.forEach(window.clearTimeout)
    setRunId((id) => id + 1)
  }, [])

  return {
    visible: messages.slice(0, count),
    typing,
    replay,
    finished: count === messages.length,
  }
}
