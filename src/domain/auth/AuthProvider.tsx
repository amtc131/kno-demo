import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react'
import { ApiUnauthorizedError } from '@/lib/api/apiClient'
import {
  fetchMe,
  login as loginRequest,
  logout as logoutRequest,
  type AuthBusiness,
  type AuthUser,
} from '@/lib/api/auth'

/**
 * Estado de sesión de la aplicación.
 *
 * No guarda ningún token: la sesión vive en una cookie HttpOnly que este código
 * no puede leer. Lo único que se recuerda en memoria es *quién* es el usuario,
 * y se descubre preguntándoselo a la API (`GET /me`) al arrancar. Por eso no
 * hay nada que persistir en localStorage: al recargar, se vuelve a preguntar.
 */
export type AuthStatus = 'loading' | 'authenticated' | 'unauthenticated'

interface AuthContextValue {
  status: AuthStatus
  user: AuthUser | null
  businesses: AuthBusiness[]
  /** Lanza el error de la API para que el formulario muestre el mensaje. */
  login: (email: string, password: string) => Promise<void>
  logout: () => Promise<void>
  /** Vuelve a preguntar a la API quién es el usuario. */
  refresh: () => Promise<void>
  /** Marca la sesión como perdida sin llamar al servidor (tras un 401). */
  clear: () => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<AuthStatus>('loading')
  const [user, setUser] = useState<AuthUser | null>(null)
  const [businesses, setBusinesses] = useState<AuthBusiness[]>([])

  const clear = useCallback(() => {
    setUser(null)
    setBusinesses([])
    setStatus('unauthenticated')
  }, [])

  const refresh = useCallback(async () => {
    try {
      const session = await fetchMe()
      setUser(session.user)
      setBusinesses(session.businesses)
      setStatus('authenticated')
    } catch (error) {
      // Sin sesión es el caso normal, no un fallo. Cualquier otro error
      // también deja al usuario fuera: sin identidad no hay panel que mostrar.
      if (!(error instanceof ApiUnauthorizedError)) {
        console.warn('[KNO] No se pudo verificar la sesión:', error)
      }
      clear()
    }
  }, [clear])

  // Al montar se pregunta una vez quién es el usuario.
  useEffect(() => {
    void refresh()
  }, [refresh])

  const login = useCallback(async (email: string, password: string) => {
    // El error sube tal cual: el formulario decide qué mensaje enseñar.
    const session = await loginRequest(email, password)
    setUser(session.user)
    setBusinesses(session.businesses)
    setStatus('authenticated')
  }, [])

  const logout = useCallback(async () => {
    try {
      await logoutRequest()
    } catch (error) {
      // Si el servidor falla al cerrar, la sesión local se cierra igual: dejar
      // al usuario "dentro" sería peor que perder la llamada.
      console.warn('[KNO] No se pudo cerrar la sesión en el servidor:', error)
    }
    clear()
  }, [clear])

  const value = useMemo<AuthContextValue>(
    () => ({ status, user, businesses, login, logout, refresh, clear }),
    [status, user, businesses, login, logout, refresh, clear],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth debe usarse dentro de <AuthProvider>')
  }
  return context
}
