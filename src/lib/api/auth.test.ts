import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { SessionResponse } from '@/lib/api/auth'

const session: SessionResponse = {
  user: { id: 'usr-1', email: 'dueno@yin-barber.mx' },
  businesses: [{ id: 'yin-barber', slug: 'yin-barber', name: 'Yin Barber', role: 'owner' }],
}

async function loadAuth() {
  vi.resetModules()
  vi.stubEnv('VITE_API_URL', 'http://localhost:8081')
  return {
    ...(await import('@/lib/api/auth')),
    ...(await import('@/lib/api/apiClient')),
  }
}

function mockFetch(status = 200, body: unknown = session) {
  const spy = vi.fn((_input: RequestInfo | URL, _init?: RequestInit) =>
    Promise.resolve(
      new Response(status === 204 ? null : JSON.stringify(body), { status }),
    ),
  )
  vi.stubGlobal('fetch', spy)
  return spy
}

beforeEach(() => {
  vi.stubEnv('VITE_API_URL', 'http://localhost:8081')
  vi.stubGlobal('document', { cookie: 'kno_csrf=token-abc' })
})

afterEach(() => {
  vi.unstubAllEnvs()
  vi.unstubAllGlobals()
  vi.resetModules()
})

describe('login', () => {
  it('manda email y contraseña y devuelve la sesión', async () => {
    const spy = mockFetch()
    const { login } = await loadAuth()

    const result = await login('dueno@yin-barber.mx', 'secreta')

    expect(result).toEqual(session)
    expect(String(spy.mock.calls[0][0])).toBe('http://localhost:8081/api/v1/auth/login')

    const init = spy.mock.calls[0][1] as RequestInit
    expect(init.method).toBe('POST')
    expect(init.credentials).toBe('include')
    expect(init.body).toBe('{"email":"dueno@yin-barber.mx","password":"secreta"}')
  })

  it('credenciales incorrectas llegan como ApiUnauthorizedError', async () => {
    mockFetch(401, { error: 'invalid_credentials' })
    const { login, ApiUnauthorizedError } = await loadAuth()

    await expect(login('a@b.mx', 'mal')).rejects.toBeInstanceOf(ApiUnauthorizedError)
  })

  it('demasiados intentos llegan como 429', async () => {
    mockFetch(429, { error: 'too_many_attempts' })
    const { login, ApiError } = await loadAuth()

    const error = await login('a@b.mx', 'mal').catch((e: unknown) => e)
    expect((error as InstanceType<typeof ApiError>).status).toBe(429)
  })
})

describe('fetchMe', () => {
  it('devuelve usuario y negocios', async () => {
    const spy = mockFetch()
    const { fetchMe } = await loadAuth()

    const result = await fetchMe()

    expect(result.user.email).toBe('dueno@yin-barber.mx')
    expect(result.businesses).toHaveLength(1)
    expect(String(spy.mock.calls[0][0])).toBe('http://localhost:8081/api/v1/me')
    expect((spy.mock.calls[0][1] as RequestInit).method).toBe('GET')
  })

  it('sin sesión lanza ApiUnauthorizedError', async () => {
    mockFetch(401, { error: 'unauthorized' })
    const { fetchMe, ApiUnauthorizedError } = await loadAuth()

    await expect(fetchMe()).rejects.toBeInstanceOf(ApiUnauthorizedError)
  })
})

describe('logout', () => {
  it('llama al endpoint con CSRF y acepta 204', async () => {
    const spy = mockFetch(204)
    const { logout } = await loadAuth()

    await expect(logout()).resolves.toBeUndefined()

    const init = spy.mock.calls[0][1] as RequestInit
    expect(init.method).toBe('POST')
    expect((init.headers as Record<string, string>)['X-CSRF-Token']).toBe('token-abc')
  })
})

// La sesión vive en la cookie HttpOnly: aquí no se guarda nada.
describe('no se persiste la sesión', () => {
  it('el cliente no toca localStorage ni sessionStorage', async () => {
    const setItem = vi.fn()
    vi.stubGlobal('localStorage', { setItem, getItem: vi.fn(), removeItem: vi.fn() })
    vi.stubGlobal('sessionStorage', { setItem, getItem: vi.fn(), removeItem: vi.fn() })

    mockFetch()
    const { login, fetchMe } = await loadAuth()

    await login('dueno@yin-barber.mx', 'secreta')
    await fetchMe()

    expect(setItem).not.toHaveBeenCalled()
  })
})
