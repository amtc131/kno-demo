import BarberDemoPage from '@/routes/BarberDemoPage'
import LandingPage from '@/routes/LandingPage'
import { usePathname } from '@/lib/router'

/** Rutas de la aplicación. La landing sigue siendo la página principal. */
export const routes = {
  landing: '/',
  barberDemo: '/demo/barberia',
} as const

export default function App() {
  const pathname = usePathname()

  if (pathname === routes.barberDemo) {
    return <BarberDemoPage />
  }

  return <LandingPage />
}
