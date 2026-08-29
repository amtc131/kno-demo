/**
 * Guiones de las demostraciones visuales.
 * Son mockups: no hay conexión real con WhatsApp ni con redes sociales.
 */

export interface ChatMessage {
  from: 'cliente' | 'asistente'
  /** Cada elemento es una línea del mensaje (facilita listas de precios y horarios). */
  lines: string[]
  time: string
}

/** Conversación corta que se anima sola en la sección de WhatsApp. */
export const chatPreview: ChatMessage[] = [
  { from: 'cliente', lines: ['Hola, ¿cuánto cuesta el corte?'], time: '4:02 p.m.' },
  {
    from: 'asistente',
    lines: [
      '¡Hola! 👋 Bienvenido a Barbería El Primo.',
      '',
      '💈 Corte — $100',
      '🧔 Corte + barba — $150',
      '👦 Corte infantil — $80',
      '',
      '¿Quieres consultar los horarios disponibles?',
    ],
    time: '4:02 p.m.',
  },
  { from: 'cliente', lines: ['Sí'], time: '4:03 p.m.' },
  {
    from: 'asistente',
    lines: ['Estos son los horarios disponibles:', '', '4:00 PM', '5:00 PM', '6:00 PM', '', '¿Cuál prefieres?'],
    time: '4:03 p.m.',
  },
]

/** Conversación completa que se muestra dentro del modal "Ver demostración". */
export const chatFull: ChatMessage[] = [
  ...chatPreview,
  { from: 'cliente', lines: ['El de las 5'], time: '4:04 p.m.' },
  {
    from: 'asistente',
    lines: [
      'Perfecto. ¿Me confirmas tu nombre para apartar el lugar?',
    ],
    time: '4:04 p.m.',
  },
  { from: 'cliente', lines: ['Luis Ramírez'], time: '4:05 p.m.' },
  {
    from: 'asistente',
    lines: [
      '✅ ¡Listo, Luis! Tu cita quedó apartada.',
      '',
      '📅 Hoy a las 5:00 PM',
      '💈 Corte — $100',
      '📍 Barbería El Primo, Av. Juárez 118',
      '',
      'Te enviaremos un recordatorio una hora antes. Si necesitas cambiarla, solo escríbenos.',
    ],
    time: '4:05 p.m.',
  },
  { from: 'cliente', lines: ['Gracias!'], time: '4:05 p.m.' },
  {
    from: 'asistente',
    lines: ['¡Con gusto! Nos vemos al rato. ✂️'],
    time: '4:05 p.m.',
  },
]

/** Texto que el dueño del negocio manda junto con la foto. */
export const ownerPrompt = 'Corte + barba $150 esta semana.'

/** Publicación que genera el asistente. */
export const generatedPost = {
  headline: '💈 ¡Promoción de la semana! 🔥',
  body: ['Corte + barba por solo $150.', '', '📍 Barbería El Primo', '📲 Agenda tu cita por WhatsApp.', '', '¡Te esperamos! ✂️'],
}

/** Variante que aparece al presionar "Regenerar" (demuestra que se puede cambiar el tono). */
export const regeneratedPost = {
  headline: '✂️ Esta semana te toca verte bien',
  body: [
    'Corte + barba por $150, sin cita previa si hay lugar.',
    '',
    '📍 Barbería El Primo — Av. Juárez 118',
    '🕘 Lunes a sábado, 9:00 AM a 7:00 PM',
    '',
    'Mándanos WhatsApp y te apartamos tu horario.',
  ],
}

/** Datos del negocio ficticio usado en el ejemplo de barbería. */
export const barberShop = {
  name: 'Barbería El Primo',
  claim: 'Cortes clásicos y modernos en el centro.',
  rating: '4.9',
  reviews: 128,
  address: 'Av. Juárez 118, Centro',
  schedule: { days: 'Lunes a sábado', hours: '9:00 AM — 7:00 PM' },
  services: [
    { icon: '💈', name: 'Corte', price: '$100' },
    { icon: '🧔', name: 'Corte + barba', price: '$150' },
    { icon: '👦', name: 'Corte infantil', price: '$80' },
  ],
  gallery: [
    { label: 'Fade clásico', from: '#1f2937', to: '#4b5563' },
    { label: 'Barba perfilada', from: '#7c2d12', to: '#b45309' },
    { label: 'Corte infantil', from: '#155e75', to: '#0891b2' },
    { label: 'Diseño a navaja', from: '#3730a3', to: '#6366f1' },
  ],
  promo: {
    title: 'Promoción de la semana',
    text: 'Corte + barba por $150. Válido de lunes a jueves.',
  },
}

/** Métricas del mockup de dashboard del hero. */
export const dashboardStats = [
  { label: 'Ventas', value: 1850, prefix: '$', trend: '+12%' },
  { label: 'Citas', value: 12, prefix: '', trend: '+3' },
  { label: 'Clientes', value: 19, prefix: '', trend: '+5' },
  { label: 'Mensajes', value: 27, prefix: '', trend: '+8' },
]
