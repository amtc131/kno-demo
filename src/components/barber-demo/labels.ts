import type { BadgeTone } from '@/components/ui/Badge'
import type {
  AttentionKind,
  AttentionStatus,
  PublicationStatus,
} from '@/domain/business/types'

/**
 * Etiquetas y colores de los estados del panel.
 *
 * Son iguales para todos los negocios (una cita esperando es una cita esperando
 * en cualquier giro), por eso viven junto a la interfaz y no en la configuración
 * de cada negocio.
 */
export const statusMeta: Record<AttentionStatus, { label: string; tone: BadgeTone }> = {
  PROGRAMADA: { label: 'Programada', tone: 'neutral' },
  ESPERANDO: { label: 'Esperando', tone: 'warning' },
  EN_ATENCION: { label: 'En atención', tone: 'brand' },
  ATENDIDA: { label: 'Atendida', tone: 'success' },
  CANCELADA: { label: 'Cancelada', tone: 'danger' },
}

export const kindMeta: Record<AttentionKind, { label: string; icon: string }> = {
  cita: { label: 'Cita', icon: '📅' },
  'sin-cita': { label: 'Sin cita', icon: '🚶' },
}

export const publicationStatusMeta: Record<
  PublicationStatus,
  { label: string; tone: BadgeTone }
> = {
  BORRADOR: { label: 'Borrador', tone: 'neutral' },
  APROBADA: { label: 'Aprobada', tone: 'warning' },
  PUBLICADA: { label: 'Publicada', tone: 'success' },
}
