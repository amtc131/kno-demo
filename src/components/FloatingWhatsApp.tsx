import { WhatsAppIcon } from '@/components/icons'
import { useScrolled } from '@/hooks/useScrolled'
import { whatsappLink } from '@/lib/site'
import { cn } from '@/lib/cn'

interface FloatingWhatsAppProps {
  /** Enlace de WhatsApp. Por defecto, el de KNO. */
  href?: string
  /** Texto accesible y etiqueta visible en escritorio. */
  label?: string
}

/**
 * Botón flotante de contacto. Aparece después del hero para no competir
 * con los botones principales al abrir la página.
 */
export function FloatingWhatsApp({
  href = whatsappLink(),
  label = 'Hablar por WhatsApp',
}: FloatingWhatsAppProps = {}) {
  const visible = useScrolled(520)

  return (
    <a
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      aria-label={label}
      className={cn(
        'fixed bottom-5 right-5 z-40 flex h-14 w-14 items-center justify-center rounded-full',
        'bg-mint-500 text-surface shadow-lift transition-all duration-300 hover:bg-mint-600',
        'sm:h-auto sm:w-auto sm:gap-2 sm:px-5 sm:py-3.5',
        visible ? 'translate-y-0 opacity-100' : 'pointer-events-none translate-y-4 opacity-0',
      )}
    >
      <WhatsAppIcon className="h-7 w-7 sm:h-5 sm:w-5" />
      <span className="hidden text-sm font-semibold sm:inline">WhatsApp</span>
    </a>
  )
}
