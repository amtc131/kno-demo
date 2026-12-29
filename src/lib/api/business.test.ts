import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { BusinessIdentity } from '@/lib/api/business'

const identity: BusinessIdentity = {
  id: 'yin-barber',
  slug: 'yin-barber',
  name: 'Yin Barber',
  legalName: 'Yin Barber Barbería y Peluquería',
  category: 'Barbería y peluquería',
  phone: '52 55 0000 0000',
  whatsapp: '52 55 0000 0000',
  active: true,
}

/**
 * `apiClient` lee `VITE_API_URL` al importarse, así que cada caso reimporta el
 * módulo con el entorno ya preparado.
 */
async function loadApi(apiUrl: string | undefined) {
  vi.resetModules()
  if (apiUrl === undefined) {
    vi.stubEnv('VITE_API_URL', '')
  } else {
    vi.stubEnv('VITE_API_URL', apiUrl)
  }
  return {
    ...(await import('@/lib/api/business')),
    ...(await import('@/lib/api/apiClient')),
  }
}

function mockFetch(impl: (url: string) => Response | Promise<Response>) {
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

describe('fetchBusinessBySlug', () => {
  it('devuelve el negocio cuando la API responde 200', async () => {
    const fetchSpy = mockFetch(() => new Response(JSON.stringify(identity), { status: 200 }))
    const { fetchBusinessBySlug } = await loadApi('http://localhost:8081')

    const result = await fetchBusinessBySlug('yin-barber')

    expect(result).toEqual(identity)
    expect(fetchSpy).toHaveBeenCalledOnce()
    expect(String(fetchSpy.mock.calls[0][0])).toBe(
      'http://localhost:8081/api/v1/businesses/yin-barber',
    )
  })

  it('lanza ApiNotFoundError cuando la API responde 404', async () => {
    mockFetch(() => new Response('{"error":"not_found"}', { status: 404 }))
    const { fetchBusinessBySlug, ApiNotFoundError } = await loadApi('http://localhost:8081')

    await expect(fetchBusinessBySlug('no-existe')).rejects.toBeInstanceOf(ApiNotFoundError)
  })

  it('lanza ApiError cuando la red falla', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => Promise.reject(new TypeError('Failed to fetch'))),
    )
    const { fetchBusinessBySlug, ApiError, ApiNotFoundError } = await loadApi(
      'http://localhost:8081',
    )

    const error = await fetchBusinessBySlug('yin-barber').catch((e: unknown) => e)

    // Distinguirlo de un 404 es lo que permite decidir entre "no encontrado" y
    // el respaldo local.
    expect(error).toBeInstanceOf(ApiError)
    expect(error).not.toBeInstanceOf(ApiNotFoundError)
  })

  it('lanza ApiError cuando la API responde 500', async () => {
    mockFetch(() => new Response('boom', { status: 500 }))
    const { fetchBusinessBySlug, ApiError } = await loadApi('http://localhost:8081')

    await expect(fetchBusinessBySlug('yin-barber')).rejects.toBeInstanceOf(ApiError)
  })

  it('escapa el slug en la URL', async () => {
    const fetchSpy = mockFetch(() => new Response(JSON.stringify(identity), { status: 200 }))
    const { fetchBusinessBySlug } = await loadApi('http://localhost:8081')

    await fetchBusinessBySlug('con espacio/../otro')

    expect(String(fetchSpy.mock.calls[0][0])).toBe(
      'http://localhost:8081/api/v1/businesses/con%20espacio%2F..%2Fotro',
    )
  })
})

describe('isApiConfigured', () => {
  it('es false cuando VITE_API_URL está vacía (despliegue actual en Vercel)', async () => {
    const { isApiConfigured } = await loadApi(undefined)
    expect(isApiConfigured()).toBe(false)
  })

  it('es true cuando VITE_API_URL está definida', async () => {
    const { isApiConfigured } = await loadApi('http://localhost:8081')
    expect(isApiConfigured()).toBe(true)
  })

  it('no llama a fetch si la API no está configurada', async () => {
    const fetchSpy = mockFetch(() => new Response('{}', { status: 200 }))
    const { fetchBusinessBySlug, ApiError } = await loadApi(undefined)

    await expect(fetchBusinessBySlug('yin-barber')).rejects.toBeInstanceOf(ApiError)
    expect(fetchSpy).not.toHaveBeenCalled()
  })
})
