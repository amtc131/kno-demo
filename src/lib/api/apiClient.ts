/**
 * Cliente HTTP de la API de KNO.
 *
 * Único punto que sabe dónde vive el backend, cómo se autentica y cómo se ven
 * sus errores. Ningún componente llama a `fetch` ni conoce una URL de servidor.
 */

/** URL base de la API. Vacío = API no configurada (ver `isApiConfigured`). */
const BASE_URL = (import.meta.env.VITE_API_URL ?? '').replace(/\/+$/, '')

/** Corta la petición si la API no responde: la UI no debe quedarse colgada. */
const TIMEOUT_MS = 5000

/** Cookie que el backend emite para el doble envío CSRF. Es legible a propósito. */
const CSRF_COOKIE = 'kno_csrf'
const CSRF_HEADER = 'X-CSRF-Token'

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

/** 401: no hay sesión, o caducó. Quien lo reciba debe mandar al login. */
export class ApiUnauthorizedError extends ApiError {
  constructor() {
    super('No hay sesión activa', 401)
    this.name = 'ApiUnauthorizedError'
  }
}

/**
 * 403: hay sesión, pero no permiso (o falta el token CSRF). No es motivo para
 * cerrar la sesión: el usuario sigue siendo quien dice ser.
 */
export class ApiForbiddenError extends ApiError {
  constructor() {
    super('No tienes permiso para esta operación', 403)
    this.name = 'ApiForbiddenError'
  }
}

/**
 * Lee el token CSRF de la cookie.
 *
 * `kno_csrf` es legible desde JavaScript a propósito: el servidor la compara
 * con la cabecera. La cookie de sesión (`kno_session`) es HttpOnly y aquí no se
 * lee nunca — ni se puede.
 */
export function readCsrfToken(): string {
  if (typeof document === 'undefined') return ''

  const match = document.cookie.match(new RegExp(`(?:^|;\\s*)${CSRF_COOKIE}=([^;]*)`))
  return match ? decodeURIComponent(match[1]) : ''
}

type Method = 'GET' | 'POST' | 'PATCH' | 'DELETE'

/** Los métodos que cambian estado son los que necesitan token CSRF. */
function needsCsrf(method: Method): boolean {
  return method !== 'GET'
}

interface RequestOptions {
  /** Permite cancelar desde quien llama (por ejemplo, al desmontar). */
  signal?: AbortSignal
  /**
   * Cuerpo de la petición. Un `FormData` se envía tal cual (multipart);
   * cualquier otra cosa se serializa a JSON.
   */
  body?: unknown
  /**
   * Timeout propio, en ms. Solo para operaciones que legítimamente tardan más
   * que una lectura —subir una imagen y esperar a que se procese—; el resto usa
   * TIMEOUT_MS.
   */
  timeoutMs?: number
}

/**
 * Un `FormData` viaja como multipart y **no** debe llevar Content-Type puesto a
 * mano: el navegador lo genera junto con el `boundary`, que es imposible de
 * escribir aquí. Fijarlo rompería la petición.
 */
function isFormData(body: unknown): body is FormData {
  return typeof FormData !== 'undefined' && body instanceof FormData
}

/**
 * Petición a la API, con timeout propio.
 *
 * Siempre con `credentials: 'include'`: la sesión viaja en cookie y el
 * navegador no la envía a otro origen sin este permiso explícito.
 *
 * Devuelve el JSON tipado (o `undefined` si la respuesta no trae cuerpo) y
 * lanza el error concreto: distinguir 401, 403, 404 y el resto es lo que
 * permite que la UI reaccione distinto a cada uno.
 */
async function request<T>(method: Method, path: string, options: RequestOptions = {}): Promise<T> {
  if (!isApiConfigured()) {
    throw new ApiError('VITE_API_URL no está configurada')
  }

  const controller = new AbortController()
  const timeoutMs = options.timeoutMs ?? TIMEOUT_MS
  const timer: ReturnType<typeof setTimeout> = setTimeout(() => controller.abort(), timeoutMs)

  // Se aborta si lo pide quien llama o si vence el timeout, lo que ocurra antes.
  const onExternalAbort = () => controller.abort()
  options.signal?.addEventListener('abort', onExternalAbort)

  const multipart = isFormData(options.body)

  const headers: Record<string, string> = { Accept: 'application/json' }
  // Content-Type solo para JSON: en multipart lo pone el navegador con su
  // boundary. Ver isFormData.
  if (options.body !== undefined && !multipart) {
    headers['Content-Type'] = 'application/json'
  }
  if (needsCsrf(method)) {
    headers[CSRF_HEADER] = readCsrfToken()
  }

  try {
    const response = await fetch(`${BASE_URL}${path}`, {
      method,
      headers,
      // La sesión es una cookie: sin esto el navegador no la manda.
      credentials: 'include',
      body: options.body === undefined
        ? undefined
        : multipart
          ? (options.body as FormData)
          : JSON.stringify(options.body),
      signal: controller.signal,
    })

    if (response.status === 401) throw new ApiUnauthorizedError()
    if (response.status === 403) throw new ApiForbiddenError()
    if (response.status === 404) throw new ApiNotFoundError(path)
    if (!response.ok) {
      throw new ApiError(`La API respondió ${response.status}`, response.status)
    }

    // 204 y respuestas vacías (DELETE, logout) no traen JSON que leer.
    if (response.status === 204) return undefined as T

    const text = await response.text()
    return (text ? JSON.parse(text) : undefined) as T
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

export function apiGet<T>(path: string, options: RequestOptions = {}): Promise<T> {
  return request<T>('GET', path, options)
}

export function apiPost<T>(path: string, body?: unknown, options: RequestOptions = {}): Promise<T> {
  return request<T>('POST', path, { ...options, body })
}

export function apiPatch<T>(path: string, body?: unknown, options: RequestOptions = {}): Promise<T> {
  return request<T>('PATCH', path, { ...options, body })
}

export function apiDelete<T = void>(path: string, options: RequestOptions = {}): Promise<T> {
  return request<T>('DELETE', path, options)
}
