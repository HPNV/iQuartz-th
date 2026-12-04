import { describe, expect, it } from 'vitest'

import { validateProductForm } from './productForm'

const base = { sku: 'SF-100', name: 'Kopi Baru', price: '15000', stock: '', isActive: true }

describe('validateProductForm', () => {
  it('accepts a complete create form', () => {
    expect(validateProductForm(base, 'create')).toEqual({})
    expect(validateProductForm({ ...base, stock: '12' }, 'create')).toEqual({})
  })

  it('requires sku and name', () => {
    expect(validateProductForm({ ...base, sku: '  ' }, 'create').sku).toBe('SKU is required')
    expect(validateProductForm({ ...base, name: '' }, 'create').name).toBe('Name is required')
  })

  it('requires a whole number price', () => {
    expect(validateProductForm({ ...base, price: '' }, 'create').price).toBe('Price is required')
    expect(validateProductForm({ ...base, price: '10.5' }, 'create').price).toBe(
      'Price must be a whole number in IDR',
    )
    expect(validateProductForm({ ...base, price: '-1' }, 'create').price).toBe(
      'Price must be a whole number in IDR',
    )
  })

  it('validates opening stock only when creating', () => {
    expect(validateProductForm({ ...base, stock: 'abc' }, 'create').stock).toBe(
      'Opening stock must be a whole number',
    )
    expect(validateProductForm({ ...base, stock: 'abc' }, 'edit')).toEqual({})
  })
})
