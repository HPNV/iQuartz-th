import { describe, expect, it } from 'vitest'

import { hasFormErrors, MAX_NOTE_LENGTH, validateStockForm } from './validation'

describe('validateStockForm', () => {
  it('accepts a positive integer quantity', () => {
    expect(validateStockForm({ type: 'in', qty: '5', note: '' })).toEqual({})
    expect(validateStockForm({ type: 'out', qty: ' 12 ', note: 'restock' })).toEqual({})
  })

  it('requires a quantity', () => {
    expect(validateStockForm({ type: 'in', qty: '', note: '' }).qty).toBe('Quantity is required')
    expect(validateStockForm({ type: 'in', qty: '   ', note: '' }).qty).toBe('Quantity is required')
  })

  it('rejects decimals, negatives and non numeric values', () => {
    expect(validateStockForm({ type: 'in', qty: '1.5', note: '' }).qty).toBe(
      'Quantity must be a whole number',
    )
    expect(validateStockForm({ type: 'in', qty: '-3', note: '' }).qty).toBe(
      'Quantity must be a whole number',
    )
    expect(validateStockForm({ type: 'in', qty: 'abc', note: '' }).qty).toBe(
      'Quantity must be a whole number',
    )
  })

  it('rejects zero', () => {
    expect(validateStockForm({ type: 'out', qty: '0', note: '' }).qty).toBe(
      'Quantity must be greater than 0',
    )
  })

  it('limits the note length', () => {
    const tooLong = 'a'.repeat(MAX_NOTE_LENGTH + 1)
    expect(validateStockForm({ type: 'in', qty: '1', note: tooLong }).note).toBe(
      `Note must be at most ${MAX_NOTE_LENGTH} characters`,
    )

    const atLimit = 'a'.repeat(MAX_NOTE_LENGTH)
    expect(validateStockForm({ type: 'in', qty: '1', note: atLimit })).toEqual({})
  })

  it('reports whether any error is present', () => {
    expect(hasFormErrors({})).toBe(false)
    expect(hasFormErrors({ qty: 'Quantity is required' })).toBe(true)
  })
})
