import { Reveal, Section, SectionHeader } from '@/components/Section'
import { NodeFlow, type FlowNode } from '@/components/ui/NodeFlow'

interface Capability {
  icon: string
  title: string
  description: string
}

const capabilities: Capability[] = [
  { icon: '🌐', title: 'Presencia', description: 'Página web profesional para el negocio.' },
  { icon: '📅', title: 'Agenda', description: 'Gestiona citas y clientes que llegan sin cita.' },
  { icon: '👥', title: 'Clientes', description: 'Mantén un historial básico de clientes.' },
  { icon: '🤖', title: 'IA', description: 'Asistente para responder preguntas frecuentes.' },
  { icon: '📸', title: 'Contenido', description: 'Genera publicaciones con IA a partir de fotos.' },
  { icon: '📊', title: 'Administración', description: 'Consulta la actividad del negocio.' },
]

/** Capacidades del producto, en tarjetas sobrias con interacción sutil. */
export function Capabilities() {
  return (
    <Section id="capacidades">
      <SectionHeader
        eyebrow="La plataforma"
        title="Todo en un solo lugar."
        subtitle="Seis herramientas que trabajan juntas. Empieza por la que más falta te hace y añade el resto cuando lo necesites."
      />

      <ul className="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {capabilities.map((item, index) => (
          <li key={item.title}>
            <Reveal delay={index * 60} className="h-full">
              <article className="card card-hover group h-full p-5 sm:p-6">
                <div className="flex items-center gap-3">
                  <span
                    aria-hidden="true"
                    className="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-xl border border-line bg-surface-soft text-lg transition duration-200 group-hover:border-brand-200 group-hover:bg-brand-50"
                  >
                    {item.icon}
                  </span>
                  <h3 className="text-base font-bold tracking-tight">{item.title}</h3>
                </div>
                <p className="mt-3 text-sm leading-relaxed text-ink-soft">{item.description}</p>

                {/* Línea que se dibuja al pasar el cursor: refuerza la idea de conexión. */}
                <span
                  aria-hidden="true"
                  className="mt-5 block h-px w-8 bg-line-strong transition-all duration-300 group-hover:w-full group-hover:bg-brand-300"
                />
              </article>
            </Reveal>
          </li>
        ))}
      </ul>
    </Section>
  )
}

/**
 * Seis nodos en una fila dejan poco ancho para subtítulos: con captions el texto
 * se truncaba, así que aquí van solo las etiquetas.
 */
const workflow: FlowNode[] = [
  { icon: '🙋', label: 'Cliente' },
  { icon: '💬', label: 'Pregunta' },
  { icon: '🤖', label: 'Asistente', highlight: true },
  { icon: '📅', label: 'Agenda' },
  { icon: '👥', label: 'Cliente' },
  { icon: '📊', label: 'Negocio' },
]

/** Sección tipo workflow: el recorrido completo, de la pregunta al panel. */
export function WorkflowSection() {
  return (
    <Section id="como-funciona" className="relative overflow-hidden border-y border-line">
      <div aria-hidden="true" className="canvas absolute inset-0 -z-10" />

      <SectionHeader
        eyebrow="Cómo funciona"
        title="Menos tareas manuales. Más tiempo para tu negocio."
        subtitle="Cada paso alimenta al siguiente. Tú solo intervienes donde quieres decidir."
      />

      <Reveal className="mt-12">
        <div className="card p-5 sm:p-7">
          <NodeFlow nodes={workflow} layout="auto" />
        </div>
      </Reveal>

      <Reveal className="mt-8">
        <p className="mx-auto flex max-w-2xl items-start gap-3 rounded-xl border border-line bg-surface-panel p-5 text-sm leading-relaxed text-ink-soft">
          <span aria-hidden="true" className="text-base">
            🛡️
          </span>
          <span>
            La automatización está para <strong className="text-ink">ayudarte, no para quitarte el
            control</strong>. Tú apruebas lo importante: publicaciones, citas y mensajes.
          </span>
        </p>
      </Reveal>
    </Section>
  )
}
