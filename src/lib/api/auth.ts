import { apiGet, apiPost } from '@/lib/api/apiClient'

/**
 * Cliente de autenticación.
 *
 * La sesión vive en una cookie HttpOnly que el navegador gestiona solo: aquí no
 * se guarda ningún token, ni en memoria ni en localStorage. Estas funciones solo
 * disparan las peticiones; quien recuerda el estado es `AuthProvider`.
 */

/** Usuario autenticado, tal como lo devuelve la API. Nunca incluye el hash. */
export interface AuthUser {
  id: string
  email: string
}

/** Negocio que administra el usuario, con su rol. */
export interface AuthBusiness {
  id: string
  slug: string
  name: string
  role: string
}

/** Cuerpo de `POST /auth/login` y de `GET /me`. */
export interface SessionResponse {
  user: AuthUser
  businesses: AuthBusiness[]
}

/**
 * Inicia sesión. La API responde con `Set-Cookie` (sesión y token CSRF); el
 * navegador las guarda y este código no las toca.
 */
export function login(email: string, password: string, signal?: AbortSignal) {
  return apiPost<SessionResponse>('/api/v1/auth/login', { email, password }, { signal })
}

/** Cierra la sesión en el servidor; la API retira ambas cookies. */
export function logout(signal?: AbortSignal) {
  return apiPost<void>('/api/v1/auth/logout', undefined, { signal })
}

/** Identidad y negocios del usuario. Lanza `ApiUnauthorizedError` sin sesión. */
export function fetchMe(signal?: AbortSignal) {
  return apiGet<SessionResponse>('/api/v1/me', { signal })
}
