import type { ProductFilter } from '../lib/filters'

const FILTER_OPTIONS: Array<{ value: ProductFilter; label: string }> = [
  { value: 'all', label: 'All' },
  { value: 'active', label: 'Active' },
  { value: 'inactive', label: 'Inactive' },
  { value: 'low', label: 'Low stock (≤ 10)' },
]

type ProductToolbarProps = {
  search: string
  onSearchChange: (value: string) => void
  filter: ProductFilter
  onFilterChange: (value: ProductFilter) => void
}

export function ProductToolbar({
  search,
  onSearchChange,
  filter,
  onFilterChange,
}: ProductToolbarProps) {
  return (
    <div className="toolbar">
      <input
        type="search"
        className="search"
        placeholder="Search by SKU or name"
        aria-label="Search products by SKU or name"
        value={search}
        onChange={(event) => onSearchChange(event.target.value)}
      />

      <div className="filters" role="group" aria-label="Filter products">
        {FILTER_OPTIONS.map((option) => (
          <button
            key={option.value}
            type="button"
            aria-pressed={filter === option.value}
            onClick={() => onFilterChange(option.value)}
          >
            {option.label}
          </button>
        ))}
      </div>
    </div>
  )
}
