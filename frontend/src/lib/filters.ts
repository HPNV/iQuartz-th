import type { Product } from '../api/types'

export type ProductFilter = 'all' | 'active' | 'inactive' | 'low'

export const LOW_STOCK_THRESHOLD = 10

export function filterProducts(products: Product[], filter: ProductFilter): Product[] {
  switch (filter) {
    case 'active':
      return products.filter((product) => product.is_active)
    case 'inactive':
      return products.filter((product) => !product.is_active)
    case 'low':
      return products.filter((product) => product.stock <= LOW_STOCK_THRESHOLD)
    case 'all':
      return products
  }
}
