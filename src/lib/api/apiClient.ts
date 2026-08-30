/**
 * Cliente HTTP de la API de KNO.
 *
 * Único punto que sabe dónde vive el backend y cómo se ven sus errores. Ningún
 * componente llama a `fetch` ni conoce una URL de servidor.
 */

/** URL base de la API. Vacío = API no configurada (ver `isApiConfigured`). */
const BASE_URL = (import.meta.env.VITE_API_URL ?? '').replace(/\/+$/, '')

/** Corta la petición si la API no responde: la UI no debe quedarse colgada. */
const TIMEOUT_MS = 5000

/**
 * ¿Hay API configurada?
 *
 * En producción (Vercel) todavía no hay backend desplegado, así que
 * `VITE_API_URL` va vacío y la aplicación resuelve los negocios en local sin
 * intentar ninguna petición. Ver `useResolvedBusiness`.
 */
export function isApiConfigured(): boolean {
  return BASE_URL !== ''
}

export function apiBaseUrl(): string {
  return BASE_URL
}

/** El recurso no existe (404). Es una respuesta válida, no un fallo. */
export class ApiNotFoundError extends Error {
  constructor(path: string) {
    super(`La API no encontró ${path}`)
    this.name = 'ApiNotFoundError'
  }
}

/** La API no respondió, o respondió con un error que no sabemos interpretar. */
export class ApiError extends Error {
  readonly status: number | null

  constructor(message: string, status: number | null = null) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

interface RequestOptions {
  /** Permite cancelar desde quien llama (por ejemplo, al desmontar). */
  signal?: AbortSignal
}

/**
 * GET a la API, con timeout propio.
 *
 * Devuelve el JSON tipado o lanza `ApiNotFoundError` / `ApiError`. Distinguir
 * ambos es lo que permite que la UI muestre "no encontrado" y "no se pudo
 * cargar" de forma distinta.
 */
export async function apiGet<T>(path: string, options: RequestOptions = {}): Promise<T> {
  if (!isApiConfigured()) {
    throw new ApiError('VITE_API_URL no está configurada')
  }

  const controller = new AbortController()
  const timer: ReturnType<typeof setTimeout> = setTimeout(() => controller.abort(), TIMEOUT_MS)

  // Se aborta si lo pide quien llama o si vence el timeout, lo que ocurra antes.
  const onExternalAbort = () => controller.abort()
  options.signal?.addEventListener('abort', onExternalAbort)

  try {
    const response = await fetch(`${BASE_URL}${path}`, {
      method: 'GET',
      headers: { Accept: 'application/json' },
      signal: controller.signal,
    })

    if (response.status === 404) {
      throw new ApiNotFoundError(path)
    }
    if (!response.ok) {
      throw new ApiError(`La API respondió ${response.status}`, response.status)
    }

    return (await response.json()) as T
  } catch (error) {
    if (error instanceof ApiNotFoundError || error instanceof ApiError) {
      throw error
    }
    // Red caída, DNS, CORS, timeout o JSON inválido: todo llega aquí.
    throw new ApiError(error instanceof Error ? error.message : 'Fallo de red')
  } finally {
    clearTimeout(timer)
    options.signal?.removeEventListener('abort', onExternalAbort)
  }
}
