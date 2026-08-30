import type { CSSProperties } from 'react'
import type { BusinessTheme } from '@/domain/business/types'

/**
 * Traduce el tema del negocio a las variables CSS que ya consume `.barber-site`.
 *
 * Se aplican en línea sobre el contenedor de la página, así que ganan a los
 * valores por defecto del CSS sin duplicar hojas de estilo ni clases por
 * negocio. `--brand-soft` no se emite: el CSS lo deriva de `--brand-primary`
 * con color-mix, de modo que se adapta solo al cambiar de tema.
 */
export function businessThemeVars(theme: BusinessTheme): CSSProperties {
  const vars: Record<string, string> = {
    '--brand-primary': theme.primaryColor,
    '--brand-strong': theme.primaryStrong,
    '--bs-bg': theme.background,
    '--bs-surface': theme.surface,
    '--bs-surface-2': theme.surfaceAlt,
    '--bs-raised': theme.raised,
    '--bs-text': theme.text,
    '--bs-text-soft': theme.textSoft,
    '--bs-line': theme.line,
    '--bs-line-strong': theme.lineStrong,
    '--bs-scrim': theme.scrim,
    '--bs-glass': theme.glass,
  }

  if (theme.typography) vars['--bs-font'] = theme.typography

  return vars as CSSProperties
}
