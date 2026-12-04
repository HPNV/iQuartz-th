import type { Product } from '../api/types'

export type OrderDraftItem = {
  sku: string
  qty: string
}

export type OrderDraft = {
  customer: string
  items: OrderDraftItem[]
}

export type OrderDraftErrors = {
  customer?: string
  items?: string
}

export function parseQuantity(value: string): number | null {
  const trimmed = value.trim()
  if (!/^\d+$/.test(trimmed)) {
    return null
  }

  const qty = Number(trimmed)
  return qty > 0 ? qty : null
}

export function validateOrderDraft(draft: OrderDraft): OrderDraftErrors {
  const errors: OrderDraftErrors = {}

  if (draft.customer.trim() === '') {
    errors.customer = 'Customer name is required'
  }

  if (draft.items.length === 0) {
    errors.items = 'Add at least one item'
  } else {
    const seen = new Set<string>()
    for (const item of draft.items) {
      const sku = item.sku.trim()
      if (sku === '') {
        errors.items = 'Every item needs a SKU'
        break
      }
      if (parseQuantity(item.qty) === null) {
        errors.items = `Quantity for ${sku} must be a whole number greater than 0`
        break
      }
      if (seen.has(sku)) {
        errors.items = `Duplicate SKU: ${sku}`
        break
      }
      seen.add(sku)
    }
  }

  return errors
}

export function estimateTotal(items: OrderDraftItem[], products: Product[]): number {
  const priceBySku = new Map(products.map((product) => [product.sku, product.price]))

  let total = 0
  for (const item of items) {
    const price = priceBySku.get(item.sku)
    const qty = parseQuantity(item.qty)
    if (price === undefined || qty === null) {
      continue
    }
    total += price * qty
  }

  return total
}
