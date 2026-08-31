import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

/** `apiClient` lee VITE_API_URL al importarse: cada caso reimporta el módulo. */
async function loadClient(apiUrl = 'http://localhost:8081') {
  vi.resetModules()
  vi.stubEnv('VITE_API_URL', apiUrl)
  return import('@/lib/api/apiClient')
}

function mockFetch(status = 200, body: unknown = {}) {
  const spy = vi.fn((_input: RequestInfo | URL, _init?: RequestInit) =>
    Promise.resolve(
      new Response(status === 204 ? null : JSON.stringify(body), { status }),
    ),
  )
  vi.stubGlobal('fetch', spy)
  return spy
}

/** Simula el `document.cookie` del navegador. */
function stubCookies(cookie: string) {
  vi.stubGlobal('document', { cookie })
}

function initOf(spy: ReturnType<typeof mockFetch>, call = 0): RequestInit {
  return spy.mock.calls[call][1] as RequestInit
}

function headerOf(spy: ReturnType<typeof mockFetch>, name: string, call = 0): string | undefined {
  const headers = initOf(spy, call).headers as Record<string, string> | undefined
  return headers?.[name]
}

beforeEach(() => {
  vi.stubEnv('VITE_API_URL', 'http://localhost:8081')
  stubCookies('')
})

afterEach(() => {
  vi.unstubAllEnvs()
  vi.unstubAllGlobals()
  vi.resetModules()
})

describe('credenciales', () => {
  it('todas las peticiones envían la cookie de sesión', async () => {
    const spy = mockFetch()
    const { apiGet, apiPost, apiPatch, apiDelete } = await loadClient()

    await apiGet('/a')
    await apiPost('/b', {})
    await apiPatch('/c', {})
    await apiDelete('/d')

    for (let i = 0; i < 4; i++) {
      expect(initOf(spy, i).credentials).toBe('include')
    }
  })
})

describe('CSRF', () => {
  it('POST, PATCH y DELETE envían X-CSRF-Token desde la cookie', async () => {
    stubCookies('kno_csrf=token-abc; otra=x')
    const spy = mockFetch()
    const { apiPost, apiPatch, apiDelete } = await loadClient()

    await apiPost('/a', {})
    await apiPatch('/b', {})
    await apiDelete('/c')

    expect(headerOf(spy, 'X-CSRF-Token', 0)).toBe('token-abc')
    expect(headerOf(spy, 'X-CSRF-Token', 1)).toBe('token-abc')
    expect(headerOf(spy, 'X-CSRF-Token', 2)).toBe('token-abc')
  })

  it('GET no envía la cabecera CSRF', async () => {
    stubCookies('kno_csrf=token-abc')
    const spy = mockFetch()
    const { apiGet } = await loadClient()

    await apiGet('/a')

    expect(headerOf(spy, 'X-CSRF-Token')).toBeUndefined()
  })

  it('lee la cookie aunque no sea la primera', async () => {
    stubCookies('otra=1; kno_csrf=token-xyz; tercera=2')
    const { readCsrfToken } = await loadClient()

    expect(readCsrfToken()).toBe('token-xyz')
  })

  it('no confunde kno_session con kno_csrf', async () => {
    // kno_session es HttpOnly y nunca aparece en document.cookie; aunque
    // apareciera, no debe tomarse por el token CSRF.
    stubCookies('kno_session=secreto')
    const { readCsrfToken } = await loadClient()

    expect(readCsrfToken()).toBe('')
  })

  it('devuelve cadena vacía si no hay cookie', async () => {
    stubCookies('')
    const { readCsrfToken } = await loadClient()

    expect(readCsrfToken()).toBe('')
  })
})

describe('errores', () => {
  it('401 lanza ApiUnauthorizedError', async () => {
    mockFetch(401, { error: 'unauthorized' })
    const { apiGet, ApiUnauthorizedError } = await loadClient()

    await expect(apiGet('/me')).rejects.toBeInstanceOf(ApiUnauthorizedError)
  })

  it('403 lanza ApiForbiddenError y no es un 401', async () => {
    mockFetch(403, { error: 'forbidden' })
    const { apiPatch, ApiForbiddenError, ApiUnauthorizedError } = await loadClient()

    const error = await apiPatch('/x', {}).catch((e: unknown) => e)

    expect(error).toBeInstanceOf(ApiForbiddenError)
    expect(error).not.toBeInstanceOf(ApiUnauthorizedError)
  })

  it('404 sigue lanzando ApiNotFoundError', async () => {
    mockFetch(404)
    const { apiGet, ApiNotFoundError } = await loadClient()

    await expect(apiGet('/x')).rejects.toBeInstanceOf(ApiNotFoundError)
  })

  it('429 llega como ApiError con su status', async () => {
    mockFetch(429, { error: 'too_many_attempts' })
    const { apiPost, ApiError } = await loadClient()

    const error = await apiPost('/login', {}).catch((e: unknown) => e)

    expect(error).toBeInstanceOf(ApiError)
    expect((error as InstanceType<typeof ApiError>).status).toBe(429)
  })

  it('un fallo de red sigue siendo ApiError', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => Promise.reject(new TypeError('Failed to fetch'))),
    )
    const { apiGet, ApiError } = await loadClient()

    await expect(apiGet('/x')).rejects.toBeInstanceOf(ApiError)
  })
})

describe('cuerpo', () => {
  it('204 no intenta parsear JSON', async () => {
    mockFetch(204)
    const { apiDelete } = await loadClient()

    await expect(apiDelete('/x')).resolves.toBeUndefined()
  })

  it('el cuerpo se serializa y declara Content-Type', async () => {
    const spy = mockFetch()
    const { apiPost } = await loadClient()

    await apiPost('/x', { email: 'a@b.mx' })

    expect(initOf(spy).body).toBe('{"email":"a@b.mx"}')
    expect(headerOf(spy, 'Content-Type')).toBe('application/json')
  })

  it('sin cuerpo no se declara Content-Type', async () => {
    const spy = mockFetch(204)
    const { apiPost } = await loadClient()

    await apiPost('/logout')

    expect(initOf(spy).body).toBeUndefined()
    expect(headerOf(spy, 'Content-Type')).toBeUndefined()
  })
})
