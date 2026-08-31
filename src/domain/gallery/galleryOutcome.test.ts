import { describe, expect, it } from 'vitest'
import { galleryOutcome, toPhoto } from '@/domain/gallery/galleryOutcome'
import { ApiError, ApiNotFoundError } from '@/lib/api/apiClient'
import { resolveBusiness } from '@/domain/business/resolveBusiness'
import type { GalleryItem } from '@/lib/api/gallery'

const business = resolveBusiness({ slug: 'yin-barber' })!
// Un negocio recién dado de alta: sin fotos locales que puedan hacer de respaldo.
const sinGaleriaLocal = { ...business, gallery: [] }

function item(id: string, overrides: Partial<GalleryItem> = {}): GalleryItem {
  return {
    id,
    title: 'Trabajo reciente',
    altText: 'Corte terminado',
    imageUrl: `http://localhost:8083/api/v1/images/yin-barber/${id}/image.webp`,
    thumbnailUrl: `http://localhost:8083/api/v1/images/yin-barber/${id}/thumbnail.webp`,
    width: 800,
    height: 600,
    position: 1,
    ...overrides,
  }
}

describe('galleryOutcome', () => {
  it('usa la galería de la API cuando trae elementos', () => {
    const outcome = galleryOutcome([item('a'), item('b')], business)

    expect(outcome.status).toBe('success')
    if (outcome.status !== 'success') return
    expect(outcome.source).toBe('api')
    expect(outcome.photos).toHaveLength(2)
    expect(outcome.photos[0].src).toContain('/api/v1/images/yin-barber/a/image.webp')
  })

  it('una lista vacía es estado vacío, NO respaldo', () => {
    const outcome = galleryOutcome([], business)

    // El negocio tiene fotos locales, pero una respuesta correcta con cero
    // elementos significa que todavía no ha publicado nada.
    expect(business.gallery.length).toBeGreaterThan(0)
    expect(outcome.status).toBe('empty')
  })

  it('un fallo de red cae en la galería local', () => {
    const outcome = galleryOutcome(new ApiError('Failed to fetch'), business)

    expect(outcome.status).toBe('fallback')
    if (outcome.status !== 'fallback') return
    expect(outcome.photos).toBe(business.gallery)
  })

  it('un 5xx cae en la galería local', () => {
    const outcome = galleryOutcome(new ApiError('La API respondió 500', 500), business)
    expect(outcome.status).toBe('fallback')
  })

  it('un 404 de negocio se trata como vacío, no como respaldo', () => {
    const outcome = galleryOutcome(new ApiNotFoundError('/api/v1/businesses/x/gallery'), business)
    expect(outcome.status).toBe('empty')
  })

  it('sin galería local, un fallo de red es error', () => {
    expect(sinGaleriaLocal.gallery.length).toBe(0)

    const outcome = galleryOutcome(new ApiError('Failed to fetch'), sinGaleriaLocal)
    expect(outcome.status).toBe('error')
  })
})

describe('toPhoto', () => {
  it('conserva título, alt y URL', () => {
    const photo = toPhoto(item('a'), business)

    expect(photo.label).toBe('Trabajo reciente')
    expect(photo.alt).toBe('Corte terminado')
    expect(photo.src).toContain('image.webp')
    expect(photo.icon).toBe(business.logo)
  })

  it('cae en el título cuando no hay texto alternativo', () => {
    const photo = toPhoto(item('a', { altText: '' }), business)
    expect(photo.alt).toBe('Trabajo reciente')
  })

  it('toma los degradados del tema del negocio', () => {
    const photo = toPhoto(item('a'), business)

    expect(photo.from).toBe(business.theme.surface)
    expect(photo.to).toBe(business.theme.surfaceAlt)
  })
})
