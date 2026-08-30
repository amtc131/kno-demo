import { useEffect, useRef, useState, type ChangeEvent, type DragEvent } from 'react'
import { Button } from '@/components/Button'
import { PhotoPlaceholder } from '@/components/PhotoPlaceholder'
import { PublicationList } from '@/components/barber-demo/PublicationList'
import { useBarberDemo } from '@/components/barber-demo/DemoState'
import { useBusiness } from '@/domain/business/BusinessContext'
import { fieldClass, labelClass } from '@/lib/formStyles'
import { cn } from '@/lib/cn'

type Stage = 'inicio' | 'generando' | 'listo' | 'editando' | 'aprobada' | 'publicada'

interface PostGeneratorProps {
  /** Lleva a la página pública del negocio para ver la publicación ya publicada. */
  onGoPublic: () => void
}

export function PostGenerator({ onGoPublic }: PostGeneratorProps) {
  const business = useBusiness()
  const { postVariants, postPlaceholder } = business.content
  const { addPublication, setPublicationStatus, editPublication } = useBarberDemo()

  const [stage, setStage] = useState<Stage>('inicio')
  const [prompt, setPrompt] = useState('')
  const [variant, setVariant] = useState(0)
  const [title, setTitle] = useState('')
  const [content, setContent] = useState('')
  const [draft, setDraft] = useState({ title: '', content: '' })
  const [imageUrl, setImageUrl] = useState<string | null>(null)
  const [dragging, setDragging] = useState(false)
  /** Id de la publicación ya creada en el estado compartido. */
  const [publicationId, setPublicationId] = useState<string | null>(null)

  const inputRef = useRef<HTMLInputElement>(null)
  const timer = useRef<number>()

  // La vista previa usa una URL de objeto local; hay que liberarla al cambiarla.
  useEffect(() => {
    return () => {
      window.clearTimeout(timer.current)
    }
  }, [])

  const takeFile = (file: File | undefined) => {
    if (!file || !file.type.startsWith('image/')) return
    // No se revoca la URL anterior: si ya se usó en una publicación, seguiría mostrándose.
    setImageUrl(URL.createObjectURL(file))
  }

  const handleDrop = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault()
    setDragging(false)
    takeFile(event.dataTransfer.files?.[0])
  }

  const handleSelect = (event: ChangeEvent<HTMLInputElement>) => takeFile(event.target.files?.[0])

  /** Simula el procesamiento: no hay ninguna API de IA conectada. */
  const runGeneration = (nextVariant: number) => {
    setVariant(nextVariant)
    setStage('generando')
    setPublicationId(null)
    window.clearTimeout(timer.current)
    timer.current = window.setTimeout(() => {
      const chosen = postVariants[nextVariant % postVariants.length]
      setTitle(chosen.title)
      setContent(chosen.content)
      setStage('listo')
    }, 1000)
  }

  const startEditing = () => {
    setDraft({ title, content })
    setStage('editando')
  }

  const saveEditing = () => {
    setTitle(draft.title)
    setContent(draft.content)
    // Si ya existe como publicación, se actualiza también ahí.
    if (publicationId) editPublication(publicationId, draft)
    setStage('listo')
  }

  const approve = () => {
    const id = addPublication({ title, content, imageUrl })
    setPublicationId(id)
    setStage('aprobada')
  }

  const publish = () => {
    if (!publicationId) return
    setPublicationStatus(publicationId, 'PUBLICADA')
    setStage('publicada')
  }

  const reset = () => {
    setStage('inicio')
    setPrompt('')
    setTitle('')
    setContent('')
    setPublicationId(null)
    setVariant(0)
  }

  const hasPreview = stage !== 'inicio' && stage !== 'generando'

  return (
    <div className="space-y-8">
      <div className="grid gap-6 lg:grid-cols-2 lg:gap-8">
        {/* Paso 1 — lo que hace el dueño del negocio */}
        <article className="card p-5 sm:p-6">
          <header className="flex items-center gap-3">
            <span className="flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-lg bg-brand-500 text-sm font-bold text-surface">
              1
            </span>
            <h3 className="text-lg font-bold tracking-tight">Subir foto</h3>
          </header>

          <div
            onDragOver={(event) => {
              event.preventDefault()
              setDragging(true)
            }}
            onDragLeave={() => setDragging(false)}
            onDrop={handleDrop}
            className={cn(
              'mt-4 rounded-2xl border-2 border-dashed p-4 text-center transition',
              dragging ? 'border-brand-500 bg-brand-50' : 'border-line-strong bg-surface-soft',
            )}
          >
            {imageUrl ? (
              <div className="space-y-3">
                <img
                  src={imageUrl}
                  alt="Vista previa de la foto que subiste"
                  className="mx-auto max-h-52 w-full rounded-xl object-cover"
                />
                <Button variant="secondary" onClick={() => inputRef.current?.click()}>
                  Cambiar imagen
                </Button>
              </div>
            ) : (
              <div className="py-6">
                <p aria-hidden="true" className="text-3xl">
                  📸
                </p>
                <p className="mt-3 text-sm font-medium text-ink-soft">Arrastra una imagen aquí</p>
                <p className="my-2 text-xs text-ink-muted">o</p>
                <Button variant="secondary" onClick={() => inputRef.current?.click()}>
                  Seleccionar imagen
                </Button>
                <p className="mt-3 text-xs text-ink-muted">
                  Opcional: si no subes nada usamos una imagen de ejemplo.
                </p>
              </div>
            )}

            <input
              ref={inputRef}
              type="file"
              accept="image/*"
              onChange={handleSelect}
              className="sr-only"
              aria-label="Seleccionar imagen para la publicación"
            />
          </div>

          <div className="mt-5">
            <label htmlFor="post-prompt" className={labelClass}>
              ¿Qué quieres promocionar?
            </label>
            <input
              id="post-prompt"
              type="text"
              value={prompt}
              onChange={(event) => setPrompt(event.target.value)}
              placeholder={postPlaceholder}
              className={fieldClass}
            />
          </div>

          <Button
            size="lg"
            onClick={() => runGeneration(0)}
            disabled={stage === 'generando'}
            className="mt-4 w-full"
          >
            ✨ Generar publicación
          </Button>
        </article>

        {/* Paso 2 — vista previa y decisiones */}
        <article
          className={cn(
            'card p-5 transition-colors duration-500 sm:p-6',
            (stage === 'aprobada' || stage === 'publicada') && 'border-mint-500 bg-mint-50/40',
          )}
        >
          <header className="flex items-center gap-3">
            <span className="flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-lg bg-brand-500 text-sm font-bold text-surface">
              2
            </span>
            <h3 className="text-lg font-bold tracking-tight">Vista previa</h3>
          </header>

          {stage === 'inicio' && (
            <div className="mt-4 flex min-h-[18rem] flex-col items-center justify-center rounded-xl bg-surface-sunken px-6 text-center">
              <span aria-hidden="true" className="text-3xl">
                ✨
              </span>
              <p className="mt-3 text-sm text-ink-soft">
                Presiona <strong>Generar publicación</strong> para ver cómo quedaría.
              </p>
            </div>
          )}

          {stage === 'generando' && (
            <div className="mt-4 min-h-[18rem] rounded-xl bg-surface-sunken p-5">
              <p className="text-center text-sm font-semibold text-ink-soft" aria-live="polite">
                ✨ Preparando publicación...
              </p>
              <div className="mt-5 space-y-2.5" aria-hidden="true">
                {['w-3/4', 'w-full', 'w-5/6', 'w-2/3', 'w-4/5', 'w-1/2'].map((width, index) => (
                  <span
                    key={index}
                    className={cn('block h-3 animate-pulse rounded bg-line-strong', width)}
                    style={{ animationDelay: `${index * 120}ms` }}
                  />
                ))}
              </div>
            </div>
          )}

          {hasPreview && (
            <div className="mt-4">
              {/* Publicación tal como se vería en la página del negocio. */}
              <div className="overflow-hidden rounded-xl border border-line bg-surface-panel">
                <div className="flex items-center gap-2.5 px-3 py-2.5">
                  <span
                    aria-hidden="true"
                    className="flex h-8 w-8 items-center justify-center rounded-full bg-surface-raised text-sm text-ink"
                  >
                    {business.logo}
                  </span>
                  <div className="min-w-0">
                    <p className="truncate text-sm font-bold">{business.name}</p>
                    <p className="text-[11px] text-ink-muted">Publicación sugerida</p>
                  </div>
                </div>

                {imageUrl ? (
                  <img
                    src={imageUrl}
                    alt="Foto de la publicación"
                    className="aspect-square w-full object-cover"
                  />
                ) : (
                  <PhotoPlaceholder
                    label="Corte + barba"
                    from="#1f2937"
                    to="#4b5563"
                    icon="💈"
                    className="aspect-square w-full rounded-none"
                  />
                )}

                <div className="p-4">
                  {stage === 'editando' ? (
                    <div className="space-y-3">
                      <div>
                        <label htmlFor="post-title" className={labelClass}>
                          Título
                        </label>
                        <input
                          id="post-title"
                          type="text"
                          value={draft.title}
                          onChange={(event) => setDraft({ ...draft, title: event.target.value })}
                          className={fieldClass}
                        />
                      </div>
                      <div>
                        <label htmlFor="post-text" className={labelClass}>
                          Contenido
                        </label>
                        <textarea
                          id="post-text"
                          rows={8}
                          value={draft.content}
                          onChange={(event) => setDraft({ ...draft, content: event.target.value })}
                          className={`${fieldClass} resize-y py-3 text-sm leading-relaxed`}
                        />
                      </div>
                    </div>
                  ) : (
                    <>
                      <p className="font-bold">{title}</p>
                      <p className="mt-2 whitespace-pre-wrap text-sm leading-relaxed text-ink-soft">
                        {content}
                      </p>
                    </>
                  )}
                </div>
              </div>

              {stage === 'editando' && (
                <div className="mt-4 grid grid-cols-1 gap-2 sm:grid-cols-2">
                  <Button variant="secondary" onClick={() => setStage('listo')}>
                    Cancelar
                  </Button>
                  <Button onClick={saveEditing}>Guardar cambios</Button>
                </div>
              )}

              {stage === 'listo' && (
                <div className="mt-4 grid grid-cols-2 gap-2 sm:grid-cols-3">
                  <Button variant="secondary" onClick={startEditing} className="px-2 text-xs">
                    ✏️ Editar
                  </Button>
                  <Button
                    variant="secondary"
                    onClick={() => runGeneration(variant + 1)}
                    className="px-2 text-xs"
                  >
                    🔄 Regenerar
                  </Button>
                  <Button onClick={approve} className="col-span-2 px-2 text-xs sm:col-span-1">
                    ✅ Aprobar
                  </Button>
                </div>
              )}

              {stage === 'aprobada' && (
                <div className="animate-pop-in mt-4 rounded-xl border border-warn-500/30 bg-warn-50 p-4 text-center">
                  <p className="font-bold text-warn-500">✅ Publicación aprobada.</p>
                  <p className="mt-1 text-sm leading-relaxed text-warn-500/80">
                    Todavía no se ve en tu página. Pulsa <strong>Publicar</strong> para mostrarla.
                  </p>
                  <div className="mt-4 flex flex-col gap-2 sm:flex-row">
                    <Button variant="secondary" onClick={startEditing} className="w-full">
                      ✏️ Editar
                    </Button>
                    <Button onClick={publish} className="w-full">
                      📢 Publicar
                    </Button>
                  </div>
                </div>
              )}

              {stage === 'publicada' && (
                <div className="animate-pop-in mt-4 rounded-xl border border-mint-500/40 bg-mint-50 p-4 text-center">
                  <p className="font-bold text-mint-700">
                    ✅ Publicación publicada correctamente.
                  </p>
                  <p className="mt-1 text-sm leading-relaxed text-mint-700/80">
                    Ya aparece en <strong>📢 Promociones y novedades</strong> de tu página.
                  </p>
                  <div className="mt-4 flex flex-col gap-2 sm:flex-row">
                    <Button variant="secondary" onClick={reset} className="w-full">
                      Crear otra
                    </Button>
                    <Button onClick={onGoPublic} className="w-full">
                      🌐 Ver página pública
                    </Button>
                  </div>
                </div>
              )}
            </div>
          )}

          <p className="mt-5 rounded-xl border border-warn-500/30 bg-warn-50 px-4 py-3 text-xs leading-relaxed text-warn-500">
            En esta versión <strong>«Publicar» significa publicar en la página web del negocio</strong>,
            no en Facebook ni Instagram. Las integraciones con redes sociales llegarán más adelante.
          </p>
        </article>
      </div>

      <PublicationList />

      <div className="flex justify-center">
        <Button variant="secondary" size="lg" onClick={onGoPublic} className="w-full sm:w-auto">
          🌐 Ver página pública
        </Button>
      </div>
    </div>
  )
}
