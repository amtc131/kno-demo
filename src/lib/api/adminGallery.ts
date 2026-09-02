import { apiDelete, apiGet, apiPatch, apiPost } from '@/lib/api/apiClient'

/**
 * Cliente de la galería administrativa.
 *
 * A diferencia de `lib/api/gallery.ts` (la vista pública), esto incluye
 * borradores y exige sesión. Todas las rutas llevan el `businessId` explícito:
 * el backend comprueba además que el usuario pueda administrarlo.
 */
export interface AdminGalleryItem {
  id: string
  title: string
  altText: string
  imageUrl: string
  thumbnailUrl: string
  width: number
  height: number
  position: number
  imageId: string
  published: boolean
  createdAt: string
  updatedAt: string
}

interface AdminGalleryResponse {
  items: AdminGalleryItem[]
}

function basePath(businessId: string): string {
  return `/api/v1/admin/businesses/${encodeURIComponent(businessId)}/gallery`
}

/** Publicados y borradores, en el orden que definió el negocio. */
export async function fetchAdminGallery(
  businessId: string,
  signal?: AbortSignal,
): Promise<AdminGalleryItem[]> {
  const response = await apiGet<AdminGalleryResponse>(basePath(businessId), { signal })
  return response.items ?? []
}

/** Lo que el formulario de subida envía. Solo el archivo es obligatorio. */
export interface UploadGalleryInput {
  file: File
  title?: string
  altText?: string
}

/**
 * Subir tarda más que leer: al otro lado hay que guardar el archivo, generar el
 * WebP y su miniatura. 30s deja margen al timeout del backend (25s) sin dejar
 * la interfaz colgada para siempre.
 */
const UPLOAD_TIMEOUT_MS = 30_000

/**
 * Sube una imagen a la galería del negocio.
 *
 * El archivo va como multipart al endpoint de la API, nunca al servicio de
 * imágenes directamente: la API es quien autoriza. El elemento se crea siempre
 * como borrador; publicarlo es un paso aparte (`setPublished`).
 */
export function uploadGalleryItem(
  businessId: string,
  input: UploadGalleryInput,
  signal?: AbortSignal,
): Promise<AdminGalleryItem> {
  const form = new FormData()
  form.append('file', input.file)
  // Campos opcionales: solo se mandan si traen algo.
  if (input.title) form.append('title', input.title)
  if (input.altText) form.append('altText', input.altText)

  return apiPost<AdminGalleryItem>(`${basePath(businessId)}/upload`, form, {
    signal,
    timeoutMs: UPLOAD_TIMEOUT_MS,
  })
}

/** Publica u oculta un elemento. Devuelve el elemento ya actualizado. */
export function setPublished(
  businessId: string,
  galleryItemId: string,
  published: boolean,
  signal?: AbortSignal,
): Promise<AdminGalleryItem> {
  return apiPatch<AdminGalleryItem>(
    `${basePath(businessId)}/${encodeURIComponent(galleryItemId)}`,
    { published },
    { signal },
  )
}

/**
 * Quita el elemento de la galería. La imagen no se borra: puede volver a usarse.
 */
export function deleteGalleryItem(
  businessId: string,
  galleryItemId: string,
  signal?: AbortSignal,
): Promise<void> {
  return apiDelete(`${basePath(businessId)}/${encodeURIComponent(galleryItemId)}`, { signal })
}
