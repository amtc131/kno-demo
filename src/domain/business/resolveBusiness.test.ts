import { describe, expect, it } from 'vitest'
import { mergeBusinessIdentity, resolveBusiness } from '@/domain/business/resolveBusiness'
import type { BusinessIdentity } from '@/lib/api/business'

const local = resolveBusiness({ slug: 'yin-barber' })!

describe('resolveBusiness (registro local)', () => {
  it('encuentra el negocio por slug', () => {
    expect(local.id).toBe('yin-barber')
  })

  it('devuelve null para un slug desconocido', () => {
    expect(resolveBusiness({ slug: 'no-existe' })).toBeNull()
  })

  it('no mezcla negocios', () => {
    const maria = resolveBusiness({ slug: 'salon-maria' })
    expect(maria?.id).toBe('salon-maria')
    expect(maria?.services.every((s) => s.businessId === 'salon-maria')).toBe(true)
  })
})

describe('mergeBusinessIdentity', () => {
  const identity: BusinessIdentity = {
    id: 'yin-barber',
    slug: 'yin-barber',
    name: 'Yin Barber (desde la BD)',
    legalName: 'Razón social desde la BD',
    category: 'Otra categoría',
    phone: '521999',
    whatsapp: '521888',
    active: true,
  }

  it('la identidad de la API gana sobre la local', () => {
    const merged = mergeBusinessIdentity(local, identity)

    expect(merged.name).toBe('Yin Barber (desde la BD)')
    expect(merged.legalName).toBe('Razón social desde la BD')
    expect(merged.category).toBe('Otra categoría')
    expect(merged.phone).toBe('521999')
    expect(merged.whatsapp).toBe('521888')
  })

  it('conserva todo lo que todavía no vive en PostgreSQL', () => {
    const merged = mergeBusinessIdentity(local, identity)

    expect(merged.services).toBe(local.services)
    expect(merged.gallery).toBe(local.gallery)
    expect(merged.theme).toBe(local.theme)
    expect(merged.schedule).toBe(local.schedule)
    expect(merged.promotions).toBe(local.promotions)
    expect(merged.booking).toBe(local.booking)
    expect(merged.seed).toBe(local.seed)
  })

  it('no borra los teléfonos si la API los devuelve vacíos', () => {
    const merged = mergeBusinessIdentity(local, { ...identity, phone: '', whatsapp: '' })

    expect(merged.phone).toBe(local.phone)
    expect(merged.whatsapp).toBe(local.whatsapp)
  })

  it('no muta la configuración local', () => {
    const nameBefore = local.name
    mergeBusinessIdentity(local, identity)
    expect(local.name).toBe(nameBefore)
  })
})
