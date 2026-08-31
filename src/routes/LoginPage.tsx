import { useEffect, useState, type FormEvent } from 'react'
import { Button } from '@/components/Button'
import { Logo } from '@/components/Logo'
import { useAuth } from '@/domain/auth/AuthProvider'
import { ApiError } from '@/lib/api/apiClient'
import { fieldClass, labelClass } from '@/lib/formStyles'
import { Link, navigate } from '@/lib/router'
import { site } from '@/lib/site'

/**
 * Mensaje para el usuario a partir del error de la API.
 *
 * El backend responde lo mismo para email desconocido, contraseña incorrecta y
 * cuenta desactivada; aquí se mantiene esa indistinción, porque diferenciarlos
 * convertiría el formulario en una forma de averiguar qué correos existen.
 */
function errorMessage(error: unknown): string {
  if (error instanceof ApiError && error.status === 429) {
    return 'Demasiados intentos. Intenta nuevamente más tarde.'
  }
  if (error instanceof ApiError && error.status === 401) {
    return 'Email o contraseña incorrectos.'
  }
  if (error instanceof ApiError && error.status === null) {
    return 'No pudimos conectar con el servicio. Inténtalo de nuevo.'
  }
  return 'No pudimos iniciar sesión. Inténtalo de nuevo.'
}

export default function LoginPage() {
  const { status, login } = useAuth()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    const previous = document.title
    document.title = `Iniciar sesión · ${site.name}`
    return () => {
      document.title = previous
    }
  }, [])

  // Con sesión abierta no tiene sentido quedarse aquí.
  useEffect(() => {
    if (status === 'authenticated') {
      navigate('/panel', { replace: true })
    }
  }, [status])

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (submitting) return // evita el doble envío

    setSubmitting(true)
    setError('')

    try {
      await login(email, password)
      navigate('/panel', { replace: true })
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  if (status === 'loading' || status === 'authenticated') {
    return (
      <main
        role="status"
        aria-live="polite"
        className="flex min-h-screen items-center justify-center bg-surface px-4"
      >
        <p className="text-sm text-ink-soft">Cargando…</p>
      </main>
    )
  }

  return (
    <main className="flex min-h-screen items-center justify-center bg-surface px-4 py-10">
      <div className="w-full max-w-sm">
        <Link to="/" className="mb-8 flex justify-center" ariaLabel={`Volver a ${site.name}`}>
          <Logo className="text-xl" />
        </Link>

        <section className="panel p-6 sm:p-7">
          <h1 className="text-xl font-extrabold tracking-tight">Iniciar sesión</h1>
          <p className="mt-1.5 text-sm leading-relaxed text-ink-soft">
            Entra para administrar tu negocio.
          </p>

          <form onSubmit={handleSubmit} className="mt-6 space-y-4" noValidate>
            <div>
              <label htmlFor="login-email" className={labelClass}>
                Email
              </label>
              <input
                id="login-email"
                type="email"
                autoComplete="email"
                required
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                disabled={submitting}
                className={fieldClass}
                placeholder="tu@negocio.mx"
              />
            </div>

            <div>
              <label htmlFor="login-password" className={labelClass}>
                Contraseña
              </label>
              <input
                id="login-password"
                type="password"
                autoComplete="current-password"
                required
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                disabled={submitting}
                className={fieldClass}
              />
            </div>

            {error && (
              <p
                role="alert"
                className="rounded-xl border border-danger-500/30 bg-danger-50 px-4 py-3 text-sm leading-relaxed text-danger-500"
              >
                {error}
              </p>
            )}

            <Button type="submit" size="lg" disabled={submitting} className="w-full">
              {submitting ? 'Entrando…' : 'Entrar'}
            </Button>
          </form>
        </section>

        <p className="mt-6 text-center text-xs leading-relaxed text-ink-muted">
          ¿Todavía no tienes cuenta? Escríbenos y te damos de alta.
        </p>
      </div>
    </main>
  )
}
