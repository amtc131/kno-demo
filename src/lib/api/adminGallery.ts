import { apiDelete, apiGet, apiPatch } from '@/lib/api/apiClient'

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
