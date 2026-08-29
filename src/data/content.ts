/** Contenido editable de las secciones informativas. */

export interface Item {
  icon: string
  title: string
  description: string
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
  { icon: '📸', title: 'Redes sociales', description: 'Convierte tus fotos y promociones en contenido.' },
  {
    icon: '🔔',
    title: 'Recordatorios',
    description: 'Reduce citas olvidadas y ayuda a recuperar clientes.',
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
    question: '¿La IA publica automáticamente?',
    answer:
      'Depende de la integración disponible y del plan. El negocio mantiene el control y puede aprobar el contenido antes de publicarlo. Cuando una red social no permite la conexión automática, te entregamos la publicación lista para subirla en dos toques.',
  },
  {
    question: '¿Puedo cancelar?',
    answer:
      'Sí. El servicio es mes con mes y puedes cancelar cuando quieras avisando antes de tu siguiente fecha de cobro. La configuración inicial es un pago único y no se cobra de nuevo.',
  },
  {
    question: '¿Puedo agregar más funciones después?',
    answer:
      'Sí. El sistema puede crecer junto con el negocio. Puedes empezar con el Plan Presencia y subir de plan cuando lo necesites, conservando tu información.',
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
