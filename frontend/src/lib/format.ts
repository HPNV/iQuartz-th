const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
})

const numberFormatter = new Intl.NumberFormat('id-ID')

const relativeFormatter = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })

const dateFormatter = new Intl.DateTimeFormat('en-GB', {
  day: '2-digit',
  month: 'short',
  year: 'numeric',
})

const dateTimeFormatter = new Intl.DateTimeFormat('en-GB', {
  day: '2-digit',
  month: 'short',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
})

export function formatDateTime(iso: string): string {
  const timestamp = Date.parse(iso)
  if (Number.isNaN(timestamp)) {
    return 'Unknown'
  }

  return dateTimeFormatter.format(timestamp)
}

export function formatCurrency(value: number): string {
  return currencyFormatter.format(value).replace(/\u00A0/g, ' ')
}

export function formatNumber(value: number): string {
  return numberFormatter.format(value)
}

export function formatRelativeTime(iso: string | null, now: Date = new Date()): string {
  if (iso === null) {
    return 'No movement yet'
  }

  const timestamp = Date.parse(iso)
  if (Number.isNaN(timestamp)) {
    return 'Unknown'
  }

  const diffSeconds = Math.round((timestamp - now.getTime()) / 1000)
  const elapsed = Math.abs(diffSeconds)

  if (elapsed < 60) {
    return 'just now'
  }
  if (elapsed < 3600) {
    return relativeFormatter.format(Math.round(diffSeconds / 60), 'minute')
  }
  if (elapsed < 86400) {
    return relativeFormatter.format(Math.round(diffSeconds / 3600), 'hour')
  }
  if (elapsed < 604800) {
    return relativeFormatter.format(Math.round(diffSeconds / 86400), 'day')
  }

  return dateFormatter.format(timestamp)
}
