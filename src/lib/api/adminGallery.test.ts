import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AdminGalleryItem } from '@/lib/api/adminGallery'

const item: AdminGalleryItem = {
  id: 'gal-1',
  title: 'Trabajo reciente',
  altText: 'corte',
  imageUrl: 'http://localhost:8083/api/v1/images/yin-barber/img-1/image.webp',
  thumbnailUrl: 'http://localhost:8083/api/v1/images/yin-barber/img-1/thumbnail.webp',
  width: 800,
  height: 600,
  position: 1,
  imageId: 'img-1',
  published: false,
  createdAt: '2026-08-30T22:00:00Z',
  updatedAt: '2026-08-30T22:00:00Z',
}

async function loadAdmin() {
  vi.resetModules()
  vi.stubEnv('VITE_API_URL', 'http://localhost:8081')
  return {
    ...(await import('@/lib/api/adminGallery')),
    ...(await import('@/lib/api/apiClient')),
  }
}

function mockFetch(status = 200, body: unknown = { items: [item] }) {
  const spy = vi.fn((_input: RequestInfo | URL, _init?: RequestInit) =>
    Promise.resolve(
      new Response(status === 204 ? null : JSON.stringify(body), { status }),
    ),
  )
  vi.stubGlobal('fetch', spy)
  return spy
}

function initOf(spy: ReturnType<typeof mockFetch>): RequestInit {
  return spy.mock.calls[0][1] as RequestInit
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

describe('fetchAdminGallery', () => {
  it('lista publicados y borradores del negocio', async () => {
    const spy = mockFetch()
    const { fetchAdminGallery } = await loadAdmin()

    const items = await fetchAdminGallery('yin-barber')

    expect(items).toEqual([item])
    expect(String(spy.mock.calls[0][0])).toBe(
      'http://localhost:8081/api/v1/admin/businesses/yin-barber/gallery',
    )
    // El listado no modifica estado: no lleva CSRF.
    expect((initOf(spy).headers as Record<string, string>)['X-CSRF-Token']).toBeUndefined()
  })

  it('una galería vacía es una lista vacía', async () => {
    mockFetch(200, { items: [] })
    const { fetchAdminGallery } = await loadAdmin()

    await expect(fetchAdminGallery('yin-barber')).resolves.toEqual([])
  })

  it('sin sesión lanza ApiUnauthorizedError', async () => {
    mockFetch(401, { error: 'unauthorized' })
    const { fetchAdminGallery, ApiUnauthorizedError } = await loadAdmin()

    await expect(fetchAdminGallery('yin-barber')).rejects.toBeInstanceOf(ApiUnauthorizedError)
  })

  it('un negocio ajeno lanza ApiForbiddenError', async () => {
    mockFetch(403, { error: 'forbidden' })
    const { fetchAdminGallery, ApiForbiddenError } = await loadAdmin()

    await expect(fetchAdminGallery('salon-maria')).rejects.toBeInstanceOf(ApiForbiddenError)
  })
})

describe('setPublished', () => {
  it('publica mandando published:true y el token CSRF', async () => {
    const spy = mockFetch(200, { ...item, published: true })
    const { setPublished } = await loadAdmin()

    const updated = await setPublished('yin-barber', 'gal-1', true)

    expect(updated.published).toBe(true)
    expect(String(spy.mock.calls[0][0])).toBe(
      'http://localhost:8081/api/v1/admin/businesses/yin-barber/gallery/gal-1',
    )

    const init = initOf(spy)
    expect(init.method).toBe('PATCH')
    expect(init.body).toBe('{"published":true}')
    expect((init.headers as Record<string, string>)['X-CSRF-Token']).toBe('token-abc')
  })

  it('oculta mandando published:false', async () => {
    const spy = mockFetch(200, { ...item, published: false })
    const { setPublished } = await loadAdmin()

    const updated = await setPublished('yin-barber', 'gal-1', false)

    expect(updated.published).toBe(false)
    expect(initOf(spy).body).toBe('{"published":false}')
  })

  it('sin permiso lanza ApiForbiddenError', async () => {
    mockFetch(403, { error: 'forbidden' })
    const { setPublished, ApiForbiddenError } = await loadAdmin()

    await expect(setPublished('salon-maria', 'gal-1', true)).rejects.toBeInstanceOf(
      ApiForbiddenError,
    )
  })
})

describe('deleteGalleryItem', () => {
  it('elimina con DELETE, CSRF y acepta 204', async () => {
    const spy = mockFetch(204)
    const { deleteGalleryItem } = await loadAdmin()

    await expect(deleteGalleryItem('yin-barber', 'gal-1')).resolves.toBeUndefined()

    const init = initOf(spy)
    expect(init.method).toBe('DELETE')
    expect((init.headers as Record<string, string>)['X-CSRF-Token']).toBe('token-abc')
  })

  it('sin sesión lanza ApiUnauthorizedError', async () => {
    mockFetch(401, { error: 'unauthorized' })
    const { deleteGalleryItem, ApiUnauthorizedError } = await loadAdmin()

    await expect(deleteGalleryItem('yin-barber', 'gal-1')).rejects.toBeInstanceOf(
      ApiUnauthorizedError,
    )
  })

  it('escapa los identificadores en la URL', async () => {
    const spy = mockFetch(204)
    const { deleteGalleryItem } = await loadAdmin()

    await deleteGalleryItem('yin barber/..', 'gal 1/..')

    expect(String(spy.mock.calls[0][0])).toBe(
      'http://localhost:8081/api/v1/admin/businesses/yin%20barber%2F../gallery/gal%201%2F..',
    )
  })
})

/**
 * `File` no es global en Node 18, pero sí existe en `node:buffer`. Se usa el de
 * ahí para que el FormData conserve el nombre del archivo, como en el navegador.
 */
async function fakeFile(
  name = 'foto.jpg',
  type = 'image/jpeg',
  bytes = 'contenido-de-la-imagen',
): Promise<File> {
  const { File: NodeFile } = await import('node:buffer')
  return new NodeFile([bytes], name, { type }) as unknown as File
}

describe('uploadGalleryItem', () => {
  it('envía multipart con el archivo y los campos opcionales', async () => {
    const spy = mockFetch(201, { ...item, title: 'Corte', altText: 'degradado' })
    const { uploadGalleryItem } = await loadAdmin()

    const file = await fakeFile()
    await uploadGalleryItem('yin-barber', { file, title: 'Corte', altText: 'degradado' })

    expect(String(spy.mock.calls[0][0])).toBe(
      'http://localhost:8081/api/v1/admin/businesses/yin-barber/gallery/upload',
    )

    const init = initOf(spy)
    expect(init.method).toBe('POST')
    expect(init.body).toBeInstanceOf(FormData)

    const form = init.body as FormData
    expect(form.get('title')).toBe('Corte')
    expect(form.get('altText')).toBe('degradado')

    const sent = form.get('file') as File
    expect(sent).not.toBeNull()
    expect(sent.name).toBe('foto.jpg')
    expect(await sent.text()).toBe('contenido-de-la-imagen')
  })

  it('no fija Content-Type: el boundary lo pone el navegador', async () => {
    const spy = mockFetch(201, item)
    const { uploadGalleryItem } = await loadAdmin()

    await uploadGalleryItem('yin-barber', { file: await fakeFile() })

    const headers = initOf(spy).headers as Record<string, string>
    expect(headers['Content-Type']).toBeUndefined()
  })

  it('lleva el token CSRF y la cookie de sesión', async () => {
    const spy = mockFetch(201, item)
    const { uploadGalleryItem } = await loadAdmin()

    await uploadGalleryItem('yin-barber', { file: await fakeFile() })

    const init = initOf(spy)
    expect((init.headers as Record<string, string>)['X-CSRF-Token']).toBe('token-abc')
    expect(init.credentials).toBe('include')
  })

  it('omite los campos opcionales vacíos', async () => {
    const spy = mockFetch(201, item)
    const { uploadGalleryItem } = await loadAdmin()

    await uploadGalleryItem('yin-barber', { file: await fakeFile(), title: '', altText: '' })

    const form = initOf(spy).body as FormData
    expect(form.get('title')).toBeNull()
    expect(form.get('altText')).toBeNull()
  })

  it('un 201 devuelve el elemento creado como borrador', async () => {
    mockFetch(201, item)
    const { uploadGalleryItem } = await loadAdmin()

    const created = await uploadGalleryItem('yin-barber', { file: await fakeFile() })

    expect(created).toEqual(item)
    expect(created.published).toBe(false)
  })

  it('propaga el estado de los errores para que la UI los traduzca', async () => {
    for (const status of [400, 413, 415, 502, 503, 504]) {
      mockFetch(status, { error: 'algo', message: 'mensaje interno del backend' })
      const { uploadGalleryItem, ApiError } = await loadAdmin()

      const failure = uploadGalleryItem('yin-barber', { file: await fakeFile() })
      await expect(failure).rejects.toBeInstanceOf(ApiError)
      await expect(failure).rejects.toMatchObject({ status })
    }
  })

  it('sin sesión lanza ApiUnauthorizedError', async () => {
    mockFetch(401, { error: 'unauthorized' })
    const { uploadGalleryItem, ApiUnauthorizedError } = await loadAdmin()

    await expect(
      uploadGalleryItem('yin-barber', { file: await fakeFile() }),
    ).rejects.toBeInstanceOf(ApiUnauthorizedError)
  })

  it('un 403 (CSRF o permiso) no se confunde con falta de sesión', async () => {
    mockFetch(403, { error: 'csrf_token_invalid' })
    const { uploadGalleryItem, ApiForbiddenError } = await loadAdmin()

    await expect(
      uploadGalleryItem('yin-barber', { file: await fakeFile() }),
    ).rejects.toBeInstanceOf(ApiForbiddenError)
  })
})
