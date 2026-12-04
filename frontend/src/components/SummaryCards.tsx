import { formatCurrency, formatNumber } from '../lib/format'
import type { InventorySummary } from '../lib/summary'

type SummaryCardsProps = {
  summary: InventorySummary
  loading: boolean
}

export function SummaryCards({ summary, loading }: SummaryCardsProps) {
  const cards = [
    { label: 'Total products', value: formatNumber(summary.totalProducts) },
    { label: 'Active products', value: formatNumber(summary.activeProducts) },
    { label: 'Stock value', value: formatCurrency(summary.stockValue) },
    { label: 'Low stock (≤ 10)', value: formatNumber(summary.lowStockCount) },
  ]

  return (
    <section className="cards" aria-label="Inventory summary">
      {cards.map((card) => (
        <article className="card" key={card.label}>
          <p className="card-label">{card.label}</p>
          <p className="card-value">{loading ? '—' : card.value}</p>
        </article>
      ))}
    </section>
  )
}
