import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from 'react'
import {
  currentTime,
  initialActivity,
  initialAgenda,
  initialCustomers,
  initialPublications,
  serviceById,
  type ActivityItem,
  type AgendaEntry,
  type AttentionKind,
  type AttentionStatus,
  type Customer,
  type Publication,
  type PublicationStatus,
} from '@/data/barberDemoData'

export interface RegisterInput {
  name: string
  phone?: string
  serviceId: string
  kind: AttentionKind
}

export interface NewPublication {
  title: string
  content: string
  imageUrl: string | null
}

interface DemoState {
  agenda: AgendaEntry[]
  customers: Customer[]
  activity: ActivityItem[]
  stats: { attended: number; withAppointment: number; walkIn: number; sales: number }
  upcoming: AgendaEntry[]
  registerAttention: (input: RegisterInput) => void
  changeStatus: (id: string, status: AttentionStatus) => void

  /** Todas las publicaciones, en cualquier estado. */
  publications: Publication[]
  /** Solo las publicadas: es lo que ve el público. */
  publishedPublications: Publication[]
  /** Crea una publicación aprobada y devuelve su id. */
  addPublication: (input: NewPublication) => string
  editPublication: (id: string, changes: Partial<NewPublication>) => void
  setPublicationStatus: (id: string, status: PublicationStatus) => void
}

const DemoStateContext = createContext<DemoState | null>(null)

/** Hora del reloj real, para sellar lo que se registra durante la demostración. */
function clock(): string {
  return new Date().toLocaleTimeString('es-MX', {
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}

/** Ids únicos aunque se registren dos cosas en el mismo milisegundo. */
let idCounter = 0
function nextId(prefix: string): string {
  idCounter += 1
  return `${prefix}-${Date.now()}-${idCounter}`
}

function initials(name: string): string {
  return name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? '')
    .join('')
}

/**
 * Estado compartido de la demo. Vive en memoria: al recargar vuelve al día de ejemplo.
 * Al registrar una atención se actualizan agenda, clientes, actividad y dashboard a la vez.
 */
export function BarberDemoProvider({ children }: { children: ReactNode }) {
  const [agenda, setAgenda] = useState<AgendaEntry[]>(initialAgenda)
  const [customers, setCustomers] = useState<Customer[]>(initialCustomers)
  const [activity, setActivity] = useState<ActivityItem[]>(initialActivity)
  const [publications, setPublications] = useState<Publication[]>(initialPublications)

  const logActivity = useCallback((text: string) => {
    // El registro se arma fuera del updater: dentro sería un efecto secundario
    // y React lo ejecutaría dos veces en desarrollo (StrictMode), duplicándolo.
    const item: ActivityItem = { id: nextId('act'), time: clock(), text }
    setActivity((current) => [item, ...current])
  }, [])

  const registerAttention = useCallback(
    ({ name, phone, serviceId, kind }: RegisterInput) => {
      const time = clock()
      const service = serviceById(serviceId)
      const cleanName = name.trim()

      // Quien llega sin cita entra ya esperando; una cita nueva queda programada.
      const status: AttentionStatus = kind === 'sin-cita' ? 'ESPERANDO' : 'PROGRAMADA'

      // Los objetos se arman fuera de los updaters para que estos sean puros.
      const entry: AgendaEntry = {
        id: nextId('atencion'),
        time,
        customer: cleanName,
        phone,
        serviceId,
        kind,
        status,
      }
      const visit = { date: `Hoy, ${time}`, service: service.name, amount: service.price }
      const newCustomerId = nextId('cliente')

      setAgenda((current) => [...current, entry])

      // Si el cliente ya existe se le suma la visita; si no, se da de alta.
      setCustomers((current) => {
        const index = current.findIndex(
          (customer) => customer.name.toLowerCase() === cleanName.toLowerCase(),
        )

        if (index === -1) {
          const nuevo: Customer = {
            id: newCustomerId,
            name: cleanName,
            initials: initials(cleanName),
            phone: phone || undefined,
            visits: 1,
            lastVisit: 'Hoy',
            usualService: service.name,
            history: [visit],
          }
          return [nuevo, ...current]
        }

        const existente = current[index]
        const actualizado: Customer = {
          ...existente,
          phone: existente.phone ?? (phone || undefined),
          visits: existente.visits + 1,
          lastVisit: 'Hoy',
          history: [visit, ...existente.history],
        }
        return current.map((customer, i) => (i === index ? actualizado : customer))
      })

      logActivity(
        kind === 'sin-cita'
          ? `${cleanName} fue registrado sin cita`
          : `Nueva cita registrada para ${cleanName}`,
      )
    },
    [logActivity],
  )

  const changeStatus = useCallback(
    (id: string, status: AttentionStatus) => {
      const entry = agenda.find((item) => item.id === id)
      if (!entry || entry.status === status) return

      setAgenda((current) => current.map((item) => (item.id === id ? { ...item, status } : item)))

      if (status === 'ATENDIDA') {
        logActivity(`${entry.customer} completó su ${entry.kind === 'cita' ? 'cita' : 'atención'}`)
      } else if (status === 'EN_ATENCION') {
        logActivity(`${entry.customer} pasó a la silla`)
      } else if (status === 'ESPERANDO') {
        logActivity(`${entry.customer} llegó al negocio`)
      } else if (status === 'CANCELADA') {
        logActivity(`Se canceló la atención de ${entry.customer}`)
      }
    },
    [agenda, logActivity],
  )

  const addPublication = useCallback(
    ({ title, content, imageUrl }: NewPublication) => {
      const id = nextId('pub')
      // Nace aprobada: el dueño ya la revisó en la vista previa. Falta publicarla.
      const publication: Publication = {
        id,
        title,
        content,
        imageUrl,
        createdAt: Date.now(),
        status: 'APROBADA',
      }
      setPublications((current) => [publication, ...current])
      logActivity(`Publicación aprobada: ${title}`)
      return id
    },
    [logActivity],
  )

  const editPublication = useCallback((id: string, changes: Partial<NewPublication>) => {
    setPublications((current) =>
      current.map((item) => (item.id === id ? { ...item, ...changes } : item)),
    )
  }, [])

  const setPublicationStatus = useCallback(
    (id: string, status: PublicationStatus) => {
      const publication = publications.find((item) => item.id === id)
      if (!publication || publication.status === status) return

      setPublications((current) =>
        current.map((item) => (item.id === id ? { ...item, status } : item)),
      )

      if (status === 'PUBLICADA') {
        logActivity(`Se publicó «${publication.title}» en la página`)
      } else if (status === 'APROBADA') {
        logActivity(`Publicación aprobada: ${publication.title}`)
      }
    },
    [publications, logActivity],
  )

  const value = useMemo<DemoState>(() => {
    const attended = agenda.filter((entry) => entry.status === 'ATENDIDA')

    return {
      agenda: [...agenda].sort((a, b) => a.time.localeCompare(b.time)),
      customers,
      activity,
      stats: {
        attended: attended.length,
        withAppointment: attended.filter((entry) => entry.kind === 'cita').length,
        walkIn: attended.filter((entry) => entry.kind === 'sin-cita').length,
        sales: attended.reduce((total, entry) => total + serviceById(entry.serviceId).price, 0),
      },
      // Citas que todavía están por delante en el día.
      upcoming: agenda
        .filter((entry) => entry.status === 'PROGRAMADA' && entry.time > currentTime)
        .sort((a, b) => a.time.localeCompare(b.time)),
      registerAttention,
      changeStatus,
      publications,
      publishedPublications: publications
        .filter((item) => item.status === 'PUBLICADA')
        .sort((a, b) => b.createdAt - a.createdAt),
      addPublication,
      editPublication,
      setPublicationStatus,
    }
  }, [
    agenda,
    customers,
    activity,
    publications,
    registerAttention,
    changeStatus,
    addPublication,
    editPublication,
    setPublicationStatus,
  ])

  return <DemoStateContext.Provider value={value}>{children}</DemoStateContext.Provider>
}

export function useBarberDemo(): DemoState {
  const context = useContext(DemoStateContext)
  if (!context) {
    throw new Error('useBarberDemo debe usarse dentro de <BarberDemoProvider>')
  }
  return context
}
