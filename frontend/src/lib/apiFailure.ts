import { ApiError } from '../api/client'

export type ApiFailure = {
  code: string | null
  message: string
  details: string[]
  sku: string | null
  available: number | null
}

export function describeApiError(error: unknown): ApiFailure {
  if (!(error instanceof ApiError)) {
    return {
      code: null,
      message: 'Something went wrong. Please try again.',
      details: [],
      sku: null,
      available: null,
    }
  }

  const sku = typeof error.details.sku === 'string' ? error.details.sku : null
  const details: string[] = []

  for (const [key, value] of Object.entries(error.details)) {
    if (key === 'sku' || key === 'available') {
      continue
    }
    if (typeof value === 'string') {
      details.push(`${key}: ${value}`)
    }
  }

  return {
    code: error.code,
    message: error.message,
    details,
    sku,
    available: error.availableQuantity(),
  }
}
