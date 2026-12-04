import { describe, expect, it } from 'vitest'

import { ApiError } from '../api/client'
import { describeApiError } from './apiFailure'

describe('describeApiError', () => {
  it('falls back to a generic message for unknown failures', () => {
    expect(describeApiError(new Error('boom'))).toEqual({
      code: null,
      message: 'Something went wrong. Please try again.',
      details: [],
      sku: null,
      available: null,
    })
  })

  it('surfaces validation details from a 400 envelope', () => {
    const error = new ApiError(400, 'VALIDATION_ERROR', 'request validation failed', {
      items: 'unknown sku: SF-404',
      customer: 'customer is required',
    })

    expect(describeApiError(error)).toEqual({
      code: 'VALIDATION_ERROR',
      message: 'request validation failed',
      details: ['items: unknown sku: SF-404', 'customer: customer is required'],
      sku: null,
      available: null,
    })
  })

  it('exposes the sku and available quantity from a 409 envelope', () => {
    const error = new ApiError(409, 'INSUFFICIENT_STOCK', 'Request failed with status 409', {
      sku: 'SF-012',
      available: 13,
    })

    expect(describeApiError(error)).toEqual({
      code: 'INSUFFICIENT_STOCK',
      message: 'Request failed with status 409',
      details: [],
      sku: 'SF-012',
      available: 13,
    })
  })

  it('keeps the error code for conflict responses without a message', () => {
    const error = new ApiError(409, 'PRODUCT_HAS_HISTORY', 'Request failed with status 409')

    expect(describeApiError(error).code).toBe('PRODUCT_HAS_HISTORY')
  })
})
