import { apiGet } from '@/lib/api/apiClient'

/**
 * Elemento de la galería tal como lo devuelve
 * `GET /api/v1/businesses/{slug}/gallery`.
 *
 * La API ya hace el JOIN con las imágenes, así que el frontend resuelve la
 * sección "Trabajos" con una sola petición y sin hablar con el servicio de
 * imágenes.
 */
export interface GalleryItem {
  id: string
  title: string
  altText: string
  imageUrl: string
  thumbnailUrl: string
  width: number
  height: number
  position: number
}

interface GalleryResponse {
  items: GalleryItem[]
}

/** Solo devuelve los elementos publicados; el filtro lo aplica la API. */
export async function fetchGallery(slug: string, signal?: AbortSignal): Promise<GalleryItem[]> {
  const response = await apiGet<GalleryResponse>(
    `/api/v1/businesses/${encodeURIComponent(slug)}/gallery`,
    { signal },
  )
  return response.items ?? []
}
