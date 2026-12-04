import { describe, expect, it } from 'vitest'

import { formatCurrency, formatNumber, formatRelativeTime } from './format'

describe('formatCurrency', () => {
  it('formats IDR without decimals and thousands separators', () => {
    expect(formatCurrency(1234567)).toBe('Rp 1.234.567')
    expect(formatCurrency(0)).toBe('Rp 0')
    expect(formatCurrency(95000)).toBe('Rp 95.000')
  })
})

describe('formatNumber', () => {
  it('groups thousands', () => {
    expect(formatNumber(1200)).toBe('1.200')
    expect(formatNumber(14)).toBe('14')
  })
})

describe('formatRelativeTime', () => {
  const now = new Date('2024-05-10T12:00:00.000Z')

  it('handles a product with no movement', () => {
    expect(formatRelativeTime(null, now)).toBe('No movement yet')
  })

  it('treats the last minute as just now', () => {
    expect(formatRelativeTime('2024-05-10T11:59:45.000Z', now)).toBe('just now')
  })

  it('formats minutes, hours and days', () => {
    expect(formatRelativeTime('2024-05-10T11:50:00.000Z', now)).toBe('10 minutes ago')
    expect(formatRelativeTime('2024-05-10T10:00:00.000Z', now)).toBe('2 hours ago')
    expect(formatRelativeTime('2024-05-08T12:00:00.000Z', now)).toBe('2 days ago')
  })

  it('falls back to an absolute date for older movements', () => {
    expect(formatRelativeTime('2024-01-02T12:00:00.000Z', now)).toBe('02 Jan 2024')
  })

  it('returns unknown for an unparseable value', () => {
    expect(formatRelativeTime('not-a-date', now)).toBe('Unknown')
  })
})
