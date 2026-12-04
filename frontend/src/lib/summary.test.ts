import { describe, expect, it } from 'vitest'

import type { Product } from '../api/types'
import { summarizeProducts } from './summary'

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

describe('summarizeProducts', () => {
  it('returns zeroes for an empty list', () => {
    expect(summarizeProducts([])).toEqual({
      totalProducts: 0,
      activeProducts: 0,
      stockValue: 0,
      lowStockCount: 0,
    })
  })

  it('counts products, active products, stock value and low stock', () => {
    const summary = summarizeProducts([
      makeProduct({ id: 1, price: 1000, stock: 5, is_active: true }),
      makeProduct({ id: 2, price: 2500, stock: 10, is_active: true }),
      makeProduct({ id: 3, price: 100, stock: 0, is_active: false }),
    ])

    expect(summary).toEqual({
      totalProducts: 3,
      activeProducts: 2,
      stockValue: 1000 * 5 + 2500 * 10,
      lowStockCount: 3,
    })
  })

  it('excludes products above the low stock threshold', () => {
    const summary = summarizeProducts([
      makeProduct({ id: 1, stock: 11 }),
      makeProduct({ id: 2, stock: 10 }),
    ])

    expect(summary.lowStockCount).toBe(1)
  })
})
