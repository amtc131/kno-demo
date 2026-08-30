import { BarberSection } from '@/components/barber-demo/BarberSection'
import { useBusiness } from '@/domain/business/BusinessContext'

/**
 * Redes del negocio.
 *
 * Mientras una red no tenga URL real (`url === null`) se muestra como pendiente
 * de conectar, no como un enlace que no lleva a ninguna parte: la página no
 * afirma que la cuenta ya existe. Cuando KNO guarde la URL, el mismo elemento
 * pasa a ser un enlace real sin tocar nada más.
 */
export function Social() {
  const { socialLinks } = useBusiness()
  const connected = socialLinks.filter((link) => link.url)

  return (
    <BarberSection
      id="barberia-redes"
      eyebrow="Comunidad"
      title="Síguenos"
      subtitle={
        connected.length > 0
          ? 'Nuevos cortes y promociones cada semana.'
          : 'Las cuentas del negocio aparecerán aquí en cuanto se conecten.'
      }
    >
      <ul className="flex flex-wrap gap-3">
        {socialLinks.map((link) =>
          link.url ? (
            <li key={link.id}>
              <a
                href={link.url}
                target="_blank"
                rel="noopener noreferrer"
                className="barber-btn-ghost min-w-[9rem]"
              >
                <span aria-hidden="true">{link.icon}</span>
                {link.label}
              </a>
            </li>
          ) : (
            <li key={link.id}>
              <span className="flex min-h-[48px] min-w-[9rem] items-center justify-center gap-2 rounded-xl border border-dashed border-[color:var(--bs-line-strong)] px-6 text-sm font-bold uppercase tracking-[0.08em] text-[color:var(--bs-text-soft)]">
                <span aria-hidden="true" className="opacity-60">
                  {link.icon}
                </span>
                {link.label}
                <span className="ml-1 text-[10px] tracking-[0.12em] opacity-70">
                  Próximamente
                </span>
                <span className="sr-only"> — cuenta todavía no conectada</span>
              </span>
            </li>
          ),
        )}
      </ul>

      {connected.length === 0 && (
        <p className="mt-5 text-xs leading-relaxed text-[color:var(--bs-text-soft)]">
          Pendiente de conectar desde KNO.
        </p>
      )}
    </BarberSection>
  )
}
