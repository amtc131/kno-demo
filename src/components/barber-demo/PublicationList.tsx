import { useState } from 'react'
import { Button } from '@/components/Button'
import { Modal } from '@/components/Modal'
import { Badge } from '@/components/ui/Badge'
import { PhotoPlaceholder } from '@/components/PhotoPlaceholder'
import { useBarberDemo } from '@/components/barber-demo/DemoState'
import { publicationStatusMeta } from '@/components/barber-demo/labels'
import { relativeTime } from '@/domain/business/format'
import type { Publication } from '@/domain/business/types'
import { fieldClass, labelClass } from '@/lib/formStyles'

function StatusBadge({ publication }: { publication: Publication }) {
  const meta = publicationStatusMeta[publication.status]
  // self-start evita que el badge se estire al ancho de la tarjeta en móvil.
  return (
    <Badge tone={meta.tone} className="self-start sm:self-auto">
      {meta.label}
    </Badge>
  )
}

function Thumb({ publication }: { publication: Publication }) {
  if (publication.imageUrl) {
    return (
      <img
        src={publication.imageUrl}
        alt=""
        className="h-16 w-16 flex-shrink-0 rounded-xl object-cover"
      />
    )
  }
  return (
    <PhotoPlaceholder
      label={publication.photo?.label ?? ''}
      from={publication.photo?.from ?? '#1f2937'}
      to={publication.photo?.to ?? '#4b5563'}
      icon={publication.photo?.icon ?? '💈'}
      className="h-16 w-16 flex-shrink-0"
    />
  )
}

/** Lista de publicaciones del panel, con su estado y las acciones que correspondan. */
export function PublicationList() {
  const { publications, setPublicationStatus, editPublication } = useBarberDemo()
  const [viewing, setViewing] = useState<Publication | null>(null)
  const [editing, setEditing] = useState<Publication | null>(null)
  const [draft, setDraft] = useState({ title: '', content: '' })

  const openEdit = (publication: Publication) => {
    setDraft({ title: publication.title, content: publication.content })
    setEditing(publication)
  }

  const saveEdit = () => {
    if (!editing) return
    editPublication(editing.id, draft)
    setEditing(null)
  }

  return (
    <section>
      <h3 className="text-lg font-bold tracking-tight">Tus publicaciones</h3>
      <p className="mt-1 text-sm text-ink-soft">
        Solo las <strong>publicadas</strong> se ven en la página del negocio.
      </p>

      <ul className="mt-4 space-y-3">
        {publications.map((publication) => (
          <li key={publication.id} className="card flex flex-col gap-4 p-4 sm:flex-row sm:items-center">
            <Thumb publication={publication} />

            <div className="min-w-0 flex-1">
              <p className="truncate font-bold tracking-tight">{publication.title}</p>
              <p className="truncate text-sm text-ink-soft">
                {publication.content.split('\n')[0]}
              </p>
              <p className="mt-1 text-xs text-ink-muted">{relativeTime(publication.createdAt)}</p>
            </div>

            <StatusBadge publication={publication} />

            <div className="flex flex-wrap items-center gap-2 sm:justify-end">
              <button
                type="button"
                onClick={() => setViewing(publication)}
                className="min-h-[44px] flex-shrink-0 whitespace-nowrap rounded-xl px-3 text-sm font-semibold text-ink-soft transition hover:bg-surface-sunken"
              >
                Ver
              </button>

              {publication.status !== 'PUBLICADA' && (
                <button
                  type="button"
                  onClick={() => openEdit(publication)}
                  className="min-h-[44px] flex-shrink-0 whitespace-nowrap rounded-xl px-3 text-sm font-semibold text-ink-soft transition hover:bg-surface-sunken"
                >
                  Editar
                </button>
              )}

              {publication.status === 'BORRADOR' && (
                <Button
                  variant="secondary"
                  onClick={() => setPublicationStatus(publication.id, 'APROBADA')}
                  className="flex-shrink-0"
                >
                  ✅ Aprobar
                </Button>
              )}

              {publication.status === 'APROBADA' && (
                <Button
                  onClick={() => setPublicationStatus(publication.id, 'PUBLICADA')}
                  className="flex-shrink-0"
                >
                  📢 Publicar
                </Button>
              )}
            </div>
          </li>
        ))}
      </ul>

      {/* Ver */}
      <Modal
        open={Boolean(viewing)}
        onClose={() => setViewing(null)}
        title={viewing?.title ?? 'Publicación'}
      >
        {viewing && (
          <div className="p-5 sm:p-6">
            {viewing.imageUrl ? (
              <img
                src={viewing.imageUrl}
                alt={viewing.title}
                className="aspect-square w-full rounded-xl object-cover"
              />
            ) : (
              <PhotoPlaceholder
                label={viewing.photo?.label ?? ''}
                from={viewing.photo?.from ?? '#1f2937'}
                to={viewing.photo?.to ?? '#4b5563'}
                icon={viewing.photo?.icon ?? '💈'}
                className="aspect-square w-full"
              />
            )}
            <p className="mt-4 font-bold">{viewing.title}</p>
            <p className="mt-2 whitespace-pre-wrap text-sm leading-relaxed text-ink-soft">
              {viewing.content}
            </p>
            <div className="mt-4 flex items-center gap-3">
              <StatusBadge publication={viewing} />
              <span className="text-xs text-ink-muted">{relativeTime(viewing.createdAt)}</span>
            </div>
            <Button onClick={() => setViewing(null)} className="mt-5 w-full">
              Cerrar
            </Button>
          </div>
        )}
      </Modal>

      {/* Editar */}
      <Modal open={Boolean(editing)} onClose={() => setEditing(null)} title="Editar publicación">
        {editing && (
          <div className="space-y-4 p-5 sm:p-6">
            <div>
              <label htmlFor="pub-titulo" className={labelClass}>
                Título
              </label>
              <input
                id="pub-titulo"
                type="text"
                value={draft.title}
                onChange={(event) => setDraft({ ...draft, title: event.target.value })}
                className={fieldClass}
              />
            </div>
            <div>
              <label htmlFor="pub-contenido" className={labelClass}>
                Contenido
              </label>
              <textarea
                id="pub-contenido"
                rows={8}
                value={draft.content}
                onChange={(event) => setDraft({ ...draft, content: event.target.value })}
                className={`${fieldClass} resize-y py-3 text-sm leading-relaxed`}
              />
            </div>
            <div className="flex flex-col gap-2 sm:flex-row">
              <Button variant="secondary" onClick={() => setEditing(null)} className="w-full">
                Cancelar
              </Button>
              <Button onClick={saveEdit} className="w-full">
                Guardar cambios
              </Button>
            </div>
          </div>
        )}
      </Modal>
    </section>
  )
}
