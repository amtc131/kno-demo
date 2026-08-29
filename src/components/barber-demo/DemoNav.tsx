export type DemoView =
  | 'inicio'
  | 'agenda'
  | 'clientes'
  | 'asistente'
  | 'publicaciones'
  | 'reportes'
  | 'publica'
  | 'configuracion'

export interface DemoViewMeta {
  id: DemoView
  icon: string
  label: string
  /** Frase de apoyo bajo el título de la sección. */
  hint: string
}

/** Secciones del panel. El orden es el del sidebar. */
export const demoViews: DemoViewMeta[] = [
  {
    id: 'inicio',
    icon: '🏠',
    label: 'Inicio',
    hint: 'El resumen del día: a cuántos atendiste, cuánto llevas vendido y qué viene después.',
  },
  {
    id: 'agenda',
    icon: '📅',
    label: 'Agenda',
    hint: 'Citas y clientes que llegan sin cita, con su estado a lo largo del día.',
  },
  {
    id: 'clientes',
    icon: '👥',
    label: 'Clientes',
    hint: 'Historial básico: visitas, última vez y servicio habitual.',
  },
  {
    id: 'asistente',
    icon: '🤖',
    label: 'Asistente',
    hint: 'Responde preguntas de tus clientes usando solo la información de tu negocio.',
  },
  {
    id: 'publicaciones',
    icon: '📸',
    label: 'Publicaciones',
    hint: 'Crea contenido a partir de una foto y publícalo en tu página.',
  },
  {
    id: 'reportes',
    icon: '📊',
    label: 'Reportes',
    hint: 'Cómo se reparte tu día entre servicios, citas y clientes sin cita.',
  },
  {
    id: 'publica',
    icon: '🌐',
    label: 'Página pública',
    hint: 'Lo que ven tus clientes cuando buscan tu negocio.',
  },
  {
    id: 'configuracion',
    icon: '⚙️',
    label: 'Configuración',
    hint: 'Los datos del negocio que usa el asistente y tu página.',
  },
]
