import { ApiError, ApiForbiddenError, ApiUnauthorizedError } from '@/lib/api/apiClient'

/**
 * Reglas de la subida de trabajos, como funciones puras.
 *
 * Se comprueban aquí antes de enviar para no hacer viajar 6 MB que el servidor
 * va a rechazar, y para poder decirlo en el momento. La autoridad sigue siendo
 * el backend: estos límites son los mismos que aplica la API, repetidos por
 * cortesía con quien sube, no como control de seguridad.
 */

/** 5 MiB: el mismo MAX_UPLOAD_BYTES de la API. */
export const MAX_UPLOAD_BYTES = 5 * 1024 * 1024

/** Lo que el servicio de imágenes sabe procesar. */
export const ACCEPTED_TYPES = ['image/jpeg', 'image/png', 'image/webp'] as const

/** Valor del atributo `accept` del input, derivado de la lista de arriba. */
export const ACCEPT_ATTRIBUTE = ACCEPTED_TYPES.join(',')

export const MAX_TITLE_LENGTH = 120
export const MAX_ALT_TEXT_LENGTH = 300

export interface UploadDraft {
  file: File | null
  title: string
  altText: string
}

/**
 * Devuelve el mensaje del primer problema, o null si se puede enviar.
 *
 * Un solo mensaje a la vez: en un formulario de tres campos, listar todos los
 * fallos juntos es más ruido que ayuda.
 */
export function validateUpload(draft: UploadDraft): string | null {
  if (!draft.file) {
    return 'Elige una imagen para subir.'
  }

  /*
   * El tipo que declara el navegador puede venir vacío en algunos móviles.
   * Cuando no dice nada se deja pasar: quien decide de verdad es el servicio de
   * imágenes, que mira el contenido del archivo y no lo que diga la cabecera.
   */
  if (draft.file.type !== '' && !isAcceptedType(draft.file.type)) {
    return 'Formato no compatible. Usa JPG, PNG o WebP.'
  }
  if (draft.file.size === 0) {
    return 'El archivo está vacío.'
  }
  if (draft.file.size > MAX_UPLOAD_BYTES) {
    return `La imagen pesa ${formatBytes(draft.file.size)} y el máximo son ${formatBytes(MAX_UPLOAD_BYTES)}.`
  }

  if (draft.title.trim().length > MAX_TITLE_LENGTH) {
    return `El título no puede pasar de ${MAX_TITLE_LENGTH} caracteres.`
  }
  if (draft.altText.trim().length > MAX_ALT_TEXT_LENGTH) {
    return `La descripción no puede pasar de ${MAX_ALT_TEXT_LENGTH} caracteres.`
  }

  return null
}

function isAcceptedType(type: string): boolean {
  return (ACCEPTED_TYPES as readonly string[]).includes(type)
}

/** Tamaño legible para enseñarlo junto al archivo elegido. */
export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

/**
 * Traduce el fallo de la API a algo que el dueño del negocio pueda entender.
 *
 * Nunca se enseña el mensaje del backend tal cual: está escrito para quien
 * integra la API, no para quien sube una foto desde el celular.
 *
 * El 401 no se traduce aquí: quien llama debe cerrar la sesión y mandar al
 * login, no enseñar un texto.
 */
export function uploadErrorMessage(error: unknown): string {
  if (error instanceof ApiForbiddenError) {
    return 'No pudimos verificar tu sesión para esta acción. Recarga la página e inténtalo de nuevo.'
  }

  if (error instanceof ApiError) {
    switch (error.status) {
      case 400:
        return 'Revisa los datos seleccionados.'
      case 413:
        return 'La imagen supera el tamaño máximo permitido.'
      case 415:
        return 'Formato no compatible. Usa JPG, PNG o WebP.'
      case 502:
      case 503:
      case 504:
        return 'No pudimos procesar la imagen. Intenta nuevamente.'
      default:
        return 'No pudimos subir la imagen. Intenta nuevamente.'
    }
  }

  return 'No pudimos subir la imagen. Intenta nuevamente.'
}

/** Un 401 significa sesión perdida: se limpia y se manda al login. */
export function isSessionLost(error: unknown): boolean {
  return error instanceof ApiUnauthorizedError
}
