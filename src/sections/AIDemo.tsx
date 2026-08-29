import { useEffect, useState } from 'react'
import { Button } from '@/components/Button'
import { PhotoPlaceholder } from '@/components/PhotoPlaceholder'
import { Reveal, Section, SectionHeader } from '@/components/Section'
import { generatedPost, ownerPrompt, regeneratedPost } from '@/data/demo'
import { useInView } from '@/hooks/useInView'
import { cn } from '@/lib/cn'

type Stage = 'idle' | 'generando' | 'listo' | 'aprobado'

function StepBadge({ number, label }: { number: string; label: string }) {
  return (
    <div className="flex items-center gap-3">
      <span className="flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-lg bg-brand-500 text-sm font-bold text-surface">
        {number}
      </span>
      <h3 className="text-sm font-bold tracking-tight">{label}</h3>
    </div>
  )
}

export function AIDemo() {
  const { ref, inView } = useInView<HTMLDivElement>({ threshold: 0.3 })
  const [stage, setStage] = useState<Stage>('idle')
  const [variant, setVariant] = useState<0 | 1>(0)

  const post = variant === 0 ? generatedPost : regeneratedPost

  // Al entrar en pantalla arranca la demostración una sola vez.
  // `inView` solo pasa de false a true (el observador se desconecta al disparar),
  // por eso no hace falta incluir `stage`: hacerlo cancelaría este mismo temporizador.
  useEffect(() => {
    if (!inView) return
    setStage('generando')
    const timer = window.setTimeout(() => setStage('listo'), 1800)
    return () => window.clearTimeout(timer)
  }, [inView])

  const regenerate = () => {
    setVariant((current) => (current === 0 ? 1 : 0))
    setStage('generando')
    window.setTimeout(() => setStage('listo'), 1300)
  }

  const restart = () => {
    setVariant(0)
    setStage('generando')
    window.setTimeout(() => setStage('listo'), 1300)
  }

  return (
    <Section id="publicaciones">
      <SectionHeader
        eyebrow="Contenido con IA"
        title="Manda tus fotos. La IA te ayuda con el contenido."
        subtitle="No necesitas saber de marketing. Envía una foto y dinos qué quieres promocionar."
      />

      <div ref={ref} className="mt-12 grid gap-6 lg:grid-cols-3 lg:gap-5">
        {/* Paso 1 — lo que manda el dueño del negocio */}
        <Reveal className="h-full">
          <article className="card h-full p-5">
            <StepBadge number="1" label="Mandas tu foto" />
            <PhotoPlaceholder
              label="Corte + barba"
              from="#1f2937"
              to="#4b5563"
              className="mt-4 h-40 w-full"
            />
            <div className="mt-4 flex justify-end">
              <p className="max-w-[85%] rounded-2xl rounded-br-md bg-surface-raised px-3.5 py-2.5 text-[13px] leading-relaxed">
                {ownerPrompt}
                <span className="mt-1 block text-right text-[10px] text-ink-muted">10:12 a.m.</span>
              </p>
            </div>
          </article>
        </Reveal>

        {/* Paso 2 — el asistente trabaja */}
        <Reveal delay={100} className="h-full">
          <article className="card h-full p-5">
            <StepBadge number="2" label="La IA prepara la publicación" />
            <div className="mt-4 flex h-40 flex-col items-center justify-center rounded-xl bg-surface-sunken">
              <span
                aria-hidden="true"
                className={cn('text-3xl', stage === 'generando' && 'animate-pulse')}
              >
                🤖
              </span>
              <p className="mt-3 text-sm font-semibold text-ink-soft" aria-live="polite">
                {stage === 'generando' ? 'Preparando publicación…' : 'Publicación lista'}
              </p>
            </div>

            <ul className="mt-4 space-y-2 text-xs text-ink-soft">
              {[
                'Lee tu mensaje y tu foto',
                'Usa los datos de tu negocio',
                'Escribe el texto listo para publicar',
              ].map((line, index) => (
                <li key={line} className="flex items-center gap-2">
                  <span
                    aria-hidden="true"
                    className={cn(
                      'h-1.5 w-1.5 rounded-full transition-colors duration-500',
                      stage === 'generando' ? 'bg-brand-300' : 'bg-mint-500',
                    )}
                    style={{ transitionDelay: `${index * 120}ms` }}
                  />
                  {line}
                </li>
              ))}
            </ul>
          </article>
        </Reveal>

        {/* Paso 3 — resultado aprobable */}
        <Reveal delay={200} className="h-full">
          <article
            className={cn(
              'card h-full p-5 transition-colors duration-500',
              stage === 'aprobado' && 'border-mint-500 bg-mint-50/50',
            )}
          >
            <StepBadge number="3" label="Tú decides" />

            <div className="mt-4 min-h-[13rem] rounded-xl border border-line bg-surface-panel p-4">
              {stage === 'generando' ? (
                <div className="space-y-2.5" aria-hidden="true">
                  {['w-3/4', 'w-full', 'w-5/6', 'w-2/3', 'w-4/5'].map((width, index) => (
                    <span
                      key={index}
                      className={cn('block h-3 animate-pulse rounded bg-line-strong', width)}
                      style={{ animationDelay: `${index * 120}ms` }}
                    />
                  ))}
                </div>
              ) : (
                <div key={variant} className="animate-fade-up text-sm leading-relaxed">
                  <p className="font-bold">{post.headline}</p>
                  {post.body.map((line, index) =>
                    line === '' ? (
                      <span key={index} className="block h-2" aria-hidden="true" />
                    ) : (
                      <p key={index} className="text-ink-soft">
                        {line}
                      </p>
                    ),
                  )}
                </div>
              )}
            </div>

            {stage === 'aprobado' ? (
              <div className="mt-4 animate-pop-in rounded-xl border border-mint-500/40 bg-mint-50 p-4 text-center">
                <p className="text-sm font-bold text-mint-700">✓ Publicación aprobada</p>
                <p className="mt-1 text-xs leading-relaxed text-mint-700/80">
                  Queda guardada y lista para publicarse.
                </p>
                <button
                  type="button"
                  onClick={restart}
                  className="mt-3 text-xs font-semibold text-mint-700 underline underline-offset-2 hover:text-mint-600"
                >
                  Ver el ejemplo otra vez
                </button>
              </div>
            ) : (
              <div className="mt-4 grid grid-cols-2 gap-2 sm:grid-cols-3">
                <Button variant="secondary" disabled={stage === 'generando'} className="px-2 text-xs">
                  Editar
                </Button>
                <Button
                  variant="secondary"
                  onClick={regenerate}
                  disabled={stage === 'generando'}
                  className="px-2 text-xs"
                >
                  Regenerar
                </Button>
                <Button
                  onClick={() => setStage('aprobado')}
                  disabled={stage === 'generando'}
                  className="col-span-2 px-2 text-xs sm:col-span-1"
                >
                  Aprobar
                </Button>
              </div>
            )}
          </article>
        </Reveal>
      </div>

      <Reveal className="mt-8">
        <p className="mx-auto max-w-3xl rounded-xl border border-warn-500/30 bg-warn-50 px-4 py-3 text-center text-xs leading-relaxed text-warn-500">
          En planes compatibles, estas publicaciones podrán conectarse con tus redes sociales. La
          conexión automática con Facebook e Instagram{' '}
          <strong>depende de la disponibilidad de cada plataforma</strong>; cuando no está
          disponible, te entregamos la publicación lista para subirla tú.
        </p>
      </Reveal>
    </Section>
  )
}
