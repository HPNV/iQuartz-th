import type { StockDirection } from '../api/types'

export const MAX_NOTE_LENGTH = 255

export type StockFormValues = {
  type: StockDirection
  qty: string
  note: string
}

export type StockFormErrors = {
  qty?: string
  note?: string
}

export function validateStockForm(values: StockFormValues): StockFormErrors {
  const errors: StockFormErrors = {}
  const qty = values.qty.trim()

  if (qty === '') {
    errors.qty = 'Quantity is required'
  } else if (!/^\d+$/.test(qty)) {
    errors.qty = 'Quantity must be a whole number'
  } else if (Number(qty) <= 0) {
    errors.qty = 'Quantity must be greater than 0'
  }

  if (values.note.trim().length > MAX_NOTE_LENGTH) {
    errors.note = `Note must be at most ${MAX_NOTE_LENGTH} characters`
  }

  return errors
}

export function hasFormErrors(errors: StockFormErrors): boolean {
  return Object.keys(errors).length > 0
}
