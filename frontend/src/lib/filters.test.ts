import { describe, expect, it } from 'vitest'

import type { Product } from '../api/types'
import { filterProducts } from './filters'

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

const products: Product[] = [
  makeProduct({ id: 1, sku: 'SF-001', stock: 40, is_active: true }),
  makeProduct({ id: 2, sku: 'SF-002', stock: 10, is_active: true }),
  makeProduct({ id: 3, sku: 'SF-003', stock: 0, is_active: false }),
]

describe('filterProducts', () => {
  it('returns everything for the all filter', () => {
    expect(filterProducts(products, 'all')).toHaveLength(3)
  })

  it('keeps only active products', () => {
    expect(filterProducts(products, 'active').map((product) => product.sku)).toEqual([
      'SF-001',
      'SF-002',
    ])
  })

  it('keeps only inactive products', () => {
    expect(filterProducts(products, 'inactive').map((product) => product.sku)).toEqual(['SF-003'])
  })

  it('treats stock of 10 or less as low stock', () => {
    expect(filterProducts(products, 'low').map((product) => product.sku)).toEqual([
      'SF-002',
      'SF-003',
    ])
  })

  it('does not mutate the input', () => {
    const copy = [...products]
    filterProducts(products, 'low')
    expect(products).toEqual(copy)
  })
})
