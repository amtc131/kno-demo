import { describe, expect, it } from 'vitest'
import {
  formatBytes,
  isSessionLost,
  MAX_UPLOAD_BYTES,
  uploadErrorMessage,
  validateUpload,
  type UploadDraft,
} from '@/domain/gallery/upload'
import {
  ApiError,
  ApiForbiddenError,
  ApiNotFoundError,
  ApiUnauthorizedError,
} from '@/lib/api/apiClient'

/**
 * `validateUpload` solo mira tipo, tamaño y longitudes: basta con un objeto con
 * esos campos, sin construir un File de verdad.
 */
function file(size: number, type = 'image/jpeg', name = 'foto.jpg'): File {
  return { size, type, name } as File
}

function draft(overrides: Partial<UploadDraft> = {}): UploadDraft {
  return { file: file(1024), title: '', altText: '', ...overrides }
}

describe('validateUpload', () => {
  it('acepta una imagen válida sin título ni descripción', () => {
    expect(validateUpload(draft())).toBeNull()
  })

  it('acepta JPEG, PNG y WebP', () => {
    for (const type of ['image/jpeg', 'image/png', 'image/webp']) {
      expect(validateUpload(draft({ file: file(2048, type) }))).toBeNull()
    }
  })

  it('exige archivo', () => {
    expect(validateUpload(draft({ file: null }))).toBe('Elige una imagen para subir.')
  })

  it('rechaza un formato no soportado', () => {
    expect(validateUpload(draft({ file: file(1024, 'application/pdf') }))).toBe(
      'Formato no compatible. Usa JPG, PNG o WebP.',
    )
  })

  it('deja pasar el tipo vacío: lo decide el servicio de imágenes', () => {
    // Algunos navegadores móviles no declaran el tipo del archivo.
    expect(validateUpload(draft({ file: file(1024, '') }))).toBeNull()
  })

  it('rechaza un archivo vacío', () => {
    expect(validateUpload(draft({ file: file(0) }))).toBe('El archivo está vacío.')
  })

  it('rechaza por encima de 5 MiB', () => {
    expect(validateUpload(draft({ file: file(MAX_UPLOAD_BYTES) }))).toBeNull()

    const message = validateUpload(draft({ file: file(MAX_UPLOAD_BYTES + 1) }))
    expect(message).toContain('máximo')
    expect(message).toContain('5.0 MB')
  })

  it('rechaza un título demasiado largo', () => {
    expect(validateUpload(draft({ title: 'a'.repeat(121) }))).toBe(
      'El título no puede pasar de 120 caracteres.',
    )
    expect(validateUpload(draft({ title: 'a'.repeat(120) }))).toBeNull()
  })

  it('rechaza una descripción demasiado larga', () => {
    expect(validateUpload(draft({ altText: 'a'.repeat(301) }))).toBe(
      'La descripción no puede pasar de 300 caracteres.',
    )
    expect(validateUpload(draft({ altText: 'a'.repeat(300) }))).toBeNull()
  })
})

describe('uploadErrorMessage', () => {
  it('traduce los errores de la API sin repetir el mensaje del backend', () => {
    const cases: Array<[number, string]> = [
      [400, 'Revisa los datos seleccionados.'],
      [413, 'La imagen supera el tamaño máximo permitido.'],
      [415, 'Formato no compatible. Usa JPG, PNG o WebP.'],
      [502, 'No pudimos procesar la imagen. Intenta nuevamente.'],
      [503, 'No pudimos procesar la imagen. Intenta nuevamente.'],
      [504, 'No pudimos procesar la imagen. Intenta nuevamente.'],
      [418, 'No pudimos subir la imagen. Intenta nuevamente.'],
    ]

    for (const [status, expected] of cases) {
      expect(uploadErrorMessage(new ApiError('mensaje interno', status))).toBe(expected)
    }
  })

  it('un 403 no habla de sesión cerrada', () => {
    const message = uploadErrorMessage(new ApiForbiddenError())
    expect(message).toContain('Recarga la página')
  })

  it('un fallo de red da el mensaje genérico', () => {
    expect(uploadErrorMessage(new Error('Failed to fetch'))).toBe(
      'No pudimos subir la imagen. Intenta nuevamente.',
    )
  })

  it('nunca devuelve el texto interno del backend', () => {
    const message = uploadErrorMessage(new ApiError('processing_failed: webp encode', 500))
    expect(message).not.toContain('webp')
  })
})

describe('isSessionLost', () => {
  it('solo el 401 cierra la sesión', () => {
    expect(isSessionLost(new ApiUnauthorizedError())).toBe(true)
    expect(isSessionLost(new ApiForbiddenError())).toBe(false)
    expect(isSessionLost(new ApiError('vaya', 500))).toBe(false)
    expect(isSessionLost(new ApiNotFoundError('/x'))).toBe(false)
  })
})

describe('formatBytes', () => {
  it('usa la unidad que toca', () => {
    expect(formatBytes(512)).toBe('512 B')
    expect(formatBytes(2048)).toBe('2 KB')
    expect(formatBytes(5 * 1024 * 1024)).toBe('5.0 MB')
  })
})
