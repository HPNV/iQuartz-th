import { describe, expect, it } from 'vitest'

import type { Product } from '../api/types'
import { estimateTotal, parseQuantity, validateOrderDraft } from './orderDraft'

function makeProduct(overrides: Partial<Product>): Product {
  return {
    id: 1,
    sku: 'SF-001',
    name: 'Kopi Arabika 250g',
    price: 250000,
    stock: 40,
    is_active: true,
    created_at: '2024-01-01T00:00:00.000Z',
    last_movement_at: null,
    ...overrides,
  }
}

describe('parseQuantity', () => {
  it('accepts positive whole numbers', () => {
    expect(parseQuantity('3')).toBe(3)
    expect(parseQuantity(' 12 ')).toBe(12)
  })

  it('rejects zero, negatives, decimals and text', () => {
    expect(parseQuantity('0')).toBeNull()
    expect(parseQuantity('-1')).toBeNull()
    expect(parseQuantity('1.5')).toBeNull()
    expect(parseQuantity('abc')).toBeNull()
    expect(parseQuantity('')).toBeNull()
  })
})

describe('validateOrderDraft', () => {
  it('accepts a complete draft', () => {
    expect(
      validateOrderDraft({ customer: 'Budi', items: [{ sku: 'SF-001', qty: '2' }] }),
    ).toEqual({})
  })

  it('requires a customer name', () => {
    expect(validateOrderDraft({ customer: '   ', items: [{ sku: 'SF-001', qty: '1' }] })).toEqual({
      customer: 'Customer name is required',
    })
  })

  it('requires at least one item', () => {
    expect(validateOrderDraft({ customer: 'Budi', items: [] })).toEqual({
      items: 'Add at least one item',
    })
  })

  it('rejects invalid quantities with the sku in the message', () => {
    expect(
      validateOrderDraft({ customer: 'Budi', items: [{ sku: 'SF-001', qty: '0' }] }).items,
    ).toBe('Quantity for SF-001 must be a whole number greater than 0')
  })

  it('rejects duplicate skus', () => {
    expect(
      validateOrderDraft({
        customer: 'Budi',
        items: [
          { sku: 'SF-001', qty: '1' },
          { sku: 'SF-001', qty: '2' },
        ],
      }).items,
    ).toBe('Duplicate SKU: SF-001')
  })

  it('rejects an empty sku', () => {
    expect(
      validateOrderDraft({ customer: 'Budi', items: [{ sku: ' ', qty: '1' }] }).items,
    ).toBe('Every item needs a SKU')
  })
})

describe('estimateTotal', () => {
  const products = [
    makeProduct({ sku: 'SF-001', price: 250000 }),
    makeProduct({ sku: 'SF-002', price: 180000 }),
  ]

  it('multiplies quantities by the product price', () => {
    expect(
      estimateTotal(
        [
          { sku: 'SF-001', qty: '2' },
          { sku: 'SF-002', qty: '3' },
        ],
        products,
      ),
    ).toBe(250000 * 2 + 180000 * 3)
  })

  it('ignores unknown skus and invalid quantities', () => {
    expect(
      estimateTotal(
        [
          { sku: 'SF-404', qty: '5' },
          { sku: 'SF-001', qty: 'abc' },
        ],
        products,
      ),
    ).toBe(0)
  })
})
