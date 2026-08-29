/** Contenido editable de las secciones informativas. */

export interface Item {
  icon: string
  title: string
  description: string
  /** Marca lo que todavía no existe en KNO, para no prometerlo como disponible. */
  soon?: boolean
}

export const problems: Item[] = [
  {
    icon: '📱',
    title: 'Mensajes sin responder',
    description: 'Clientes que preguntan por precios, horarios o disponibilidad.',
  },
  {
    icon: '📅',
    title: 'Citas desorganizadas',
    description: 'Reservas que se pierden o se olvidan.',
  },
  {
    icon: '📸',
    title: 'Redes abandonadas',
    description: 'No hay tiempo para publicar constantemente.',
  },
  {
    icon: '👥',
    title: 'Clientes que no regresan',
    description: 'No sabes cuándo contactar nuevamente a tus clientes.',
  },
  {
    icon: '📊',
    title: 'Poco control',
    description: 'Es difícil saber cuánto vendes y qué servicios funcionan mejor.',
  },
]

export const solutions: Item[] = [
  {
    icon: '💬',
    title: 'Atención',
    description: 'Responde preguntas frecuentes y facilita la comunicación con tus clientes.',
  },
  { icon: '📅', title: 'Citas', description: 'Organiza tus horarios y reservas.' },
  { icon: '👥', title: 'Clientes', description: 'Mantén la información de tus clientes organizada.' },
  { icon: '📸', title: 'Contenido', description: 'Convierte tus fotos y promociones en publicaciones.' },
  { icon: '🔔', title: 'Recordatorios', description: 'Ayuda a que tus clientes no olviden sus citas.' },
  { icon: '📊', title: 'Información', description: 'Consulta ventas, clientes y actividad de tu negocio.' },
]

export const services: Item[] = [
  {
    icon: '🌐',
    title: 'Página web',
    description: 'Una página profesional para que tus clientes conozcan tu negocio.',
  },
  { icon: '💬', title: 'WhatsApp', description: 'Facilita la comunicación con tus clientes.' },
  {
    icon: '🤖',
    title: 'Asistencia con IA',
    description: 'Ayuda para responder, crear contenido y organizar información.',
  },
  { icon: '📅', title: 'Agenda', description: 'Organiza tus citas y horarios.' },
  { icon: '👥', title: 'Clientes', description: 'Ten la información de tus clientes organizada.' },
  {
    icon: '📸',
    title: 'Redes sociales',
    description:
      'KNO prepara la publicación; la conexión automática con redes todavía está en desarrollo.',
    soon: true,
  },
  {
    icon: '🔔',
    title: 'Recordatorios',
    description: 'Reducir citas olvidadas y ayudar a recuperar clientes. Todavía no está listo.',
    soon: true,
  },
  { icon: '📊', title: 'Reportes', description: 'Conoce mejor cómo funciona tu negocio.' },
]

export interface Step {
  number: string
  title: string
  description: string
}

export const steps: Step[] = [
  { number: '01', title: 'El cliente escribe', description: 'El cliente contacta al negocio.' },
  { number: '02', title: 'El sistema ayuda', description: 'La información se responde y organiza.' },
  { number: '03', title: 'El negocio aprueba', description: 'El dueño mantiene el control.' },
  {
    number: '04',
    title: 'Todo queda organizado',
    description: 'Citas, clientes y contenido en un solo lugar.',
  },
]

export interface Faq {
  question: string
  answer: string
}

export const faqs: Faq[] = [
  {
    question: '¿Necesito saber de tecnología?',
    answer:
      'No. La plataforma está diseñada para ser sencilla. Si sabes usar WhatsApp, sabes usar KNO. Además te acompañamos en la configuración inicial.',
  },
  {
    question: '¿Necesito tener una página web?',
    answer:
      'No. Podemos crearla como parte del servicio, con tus servicios, precios, horarios, fotos y ubicación. Si ya tienes una, la podemos conectar.',
  },
  {
    question: '¿Necesito tener redes sociales?',
    answer:
      'No necesariamente. Podemos ayudarte a establecer tu presencia digital desde cero, o trabajar con las cuentas que ya usas.',
  },
  {
    question: '¿La IA publica automáticamente en redes sociales?',
    answer:
      'Todavía no. Hoy KNO prepara la publicación y tú la apruebas antes de usarla; la conexión automática con Facebook e Instagram es una de las cosas que estamos construyendo. Mientras tanto, te entregamos el contenido listo para subirlo en dos toques.',
  },
  {
    question: '¿Qué significa que KNO esté en etapa piloto?',
    answer:
      'Que la plataforma ya funciona, pero todavía la estamos probando con negocios reales para descubrir qué herramientas ayudan de verdad. Durante esta etapa algunos negocios pueden usar KNO sin costo a cambio de compartir su experiencia.',
  },
  {
    question: '¿Cuánto cuesta?',
    answer:
      'Durante el piloto no hay ningún costo ni contratación. Cuando KNO esté listo para abrirse al público definiremos precios, y lo hablaremos antes con los negocios que hayan participado.',
  },
  {
    question: '¿Puedo agregar más funciones después?',
    answer:
      'Sí. KNO crece junto con el negocio: puedes empezar solo con tu presencia en internet y sumar agenda, clientes o contenido cuando lo necesites, conservando tu información.',
  },
]

export const includedSupport: string[] = [
  'Configuración inicial',
  'Soporte',
  'Mantenimiento',
  'Actualizaciones',
  'Asistencia',
]

export const businessTypes: string[] = [
  'Barbería',
  'Estética o salón de belleza',
  'Taller mecánico',
  'Restaurante o fonda',
  'Tienda o abarrotes',
  'Ferretería',
  'Consultorio',
  'Otro',
]
