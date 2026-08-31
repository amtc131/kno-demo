import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { GalleryItem } from '@/lib/api/gallery'

const items: GalleryItem[] = [
  {
    id: 'g1',
    title: 'Trabajo reciente',
    altText: 'Corte terminado',
    imageUrl: 'http://localhost:8083/api/v1/images/yin-barber/img1/image.webp',
    thumbnailUrl: 'http://localhost:8083/api/v1/images/yin-barber/img1/thumbnail.webp',
    width: 800,
    height: 600,
    position: 1,
  },
]

/** `apiClient` lee VITE_API_URL al importarse: cada caso reimporta el módulo. */
async function loadApi(apiUrl: string) {
  vi.resetModules()
  vi.stubEnv('VITE_API_URL', apiUrl)
  return {
    ...(await import('@/lib/api/gallery')),
    ...(await import('@/lib/api/apiClient')),
  }
}

function mockFetch(impl: (url: string) => Response) {
  const spy = vi.fn((input: RequestInfo | URL) => Promise.resolve(impl(String(input))))
  vi.stubGlobal('fetch', spy)
  return spy
}

beforeEach(() => {
  vi.stubEnv('VITE_API_URL', 'http://localhost:8081')
})

afterEach(() => {
  vi.unstubAllEnvs()
  vi.unstubAllGlobals()
  vi.resetModules()
})

describe('fetchGallery', () => {
  it('pide la galería del slug y devuelve los elementos', async () => {
    const fetchSpy = mockFetch(() => new Response(JSON.stringify({ items }), { status: 200 }))
    const { fetchGallery } = await loadApi('http://localhost:8081')

    const result = await fetchGallery('yin-barber')

    expect(result).toEqual(items)
    expect(String(fetchSpy.mock.calls[0][0])).toBe(
      'http://localhost:8081/api/v1/businesses/yin-barber/gallery',
    )
  })

  it('devuelve lista vacía cuando el negocio no ha publicado nada', async () => {
    mockFetch(() => new Response(JSON.stringify({ items: [] }), { status: 200 }))
    const { fetchGallery } = await loadApi('http://localhost:8081')

    await expect(fetchGallery('yin-barber')).resolves.toEqual([])
  })

  it('tolera una respuesta sin campo items', async () => {
    mockFetch(() => new Response('{}', { status: 200 }))
    const { fetchGallery } = await loadApi('http://localhost:8081')

    await expect(fetchGallery('yin-barber')).resolves.toEqual([])
  })

  it('lanza ApiNotFoundError si el negocio no existe', async () => {
    mockFetch(() => new Response('{"error":"not_found"}', { status: 404 }))
    const { fetchGallery, ApiNotFoundError } = await loadApi('http://localhost:8081')

    await expect(fetchGallery('no-existe')).rejects.toBeInstanceOf(ApiNotFoundError)
  })

  it('lanza ApiError cuando la red falla', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => Promise.reject(new TypeError('Failed to fetch'))),
    )
    const { fetchGallery, ApiError, ApiNotFoundError } = await loadApi('http://localhost:8081')

    const error = await fetchGallery('yin-barber').catch((e: unknown) => e)

    expect(error).toBeInstanceOf(ApiError)
    expect(error).not.toBeInstanceOf(ApiNotFoundError)
  })

  it('escapa el slug en la URL', async () => {
    const fetchSpy = mockFetch(() => new Response(JSON.stringify({ items: [] }), { status: 200 }))
    const { fetchGallery } = await loadApi('http://localhost:8081')

    await fetchGallery('con espacio/../otro')

    expect(String(fetchSpy.mock.calls[0][0])).toBe(
      'http://localhost:8081/api/v1/businesses/con%20espacio%2F..%2Fotro/gallery',
    )
  })
})
