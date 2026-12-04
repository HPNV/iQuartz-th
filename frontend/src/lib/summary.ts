import type { Product } from '../api/types'
import { LOW_STOCK_THRESHOLD } from './filters'

export type InventorySummary = {
  totalProducts: number
  activeProducts: number
  stockValue: number
  lowStockCount: number
}

export function summarizeProducts(products: Product[]): InventorySummary {
  let activeProducts = 0
  let stockValue = 0
  let lowStockCount = 0

  for (const product of products) {
    if (product.is_active) {
      activeProducts += 1
    }
    stockValue += product.price * product.stock
    if (product.stock <= LOW_STOCK_THRESHOLD) {
      lowStockCount += 1
    }
  }

  return {
    totalProducts: products.length,
    activeProducts,
    stockValue,
    lowStockCount,
  }
}
