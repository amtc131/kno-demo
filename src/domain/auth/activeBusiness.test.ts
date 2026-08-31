import { describe, expect, it } from 'vitest'
import { hasMultipleBusinesses, pickActiveBusiness } from '@/domain/auth/activeBusiness'
import type { AuthBusiness } from '@/lib/api/auth'

const yin: AuthBusiness = {
  id: 'yin-barber',
  slug: 'yin-barber',
  name: 'Yin Barber',
  role: 'owner',
}
const maria: AuthBusiness = {
  id: 'salon-maria',
  slug: 'salon-maria',
  name: 'Salón María',
  role: 'owner',
}

describe('pickActiveBusiness', () => {
  it('con una sola membresía usa esa', () => {
    expect(pickActiveBusiness([yin])).toBe(yin)
  })

  it('sin membresías devuelve null', () => {
    expect(pickActiveBusiness([])).toBeNull()
  })

  // TEMPORAL hasta que exista el selector de negocios.
  it('con varias toma la primera', () => {
    expect(pickActiveBusiness([maria, yin])).toBe(maria)
  })

  it('sale de las membresías, nunca de un id fijo', () => {
    // Un negocio cualquiera funciona igual: no hay nada codificado a mano.
    const otro: AuthBusiness = { id: 'taller-juan', slug: 'taller-juan', name: 'Taller', role: 'owner' }
    expect(pickActiveBusiness([otro])?.id).toBe('taller-juan')
  })
})

describe('hasMultipleBusinesses', () => {
  it('avisa solo cuando hay más de uno', () => {
    expect(hasMultipleBusinesses([])).toBe(false)
    expect(hasMultipleBusinesses([yin])).toBe(false)
    expect(hasMultipleBusinesses([yin, maria])).toBe(true)
  })
})
