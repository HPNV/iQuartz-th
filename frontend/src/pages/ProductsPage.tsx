import { useMemo, useState } from 'react'

import type { Product } from '../api/types'
import { AdjustStockModal } from '../components/AdjustStockModal'
import { ProductTable } from '../components/ProductTable'
import { ProductToolbar } from '../components/ProductToolbar'
import { SummaryCards } from '../components/SummaryCards'
import { useDebounce } from '../hooks/useDebounce'
import { useInventorySummary } from '../hooks/useInventorySummary'
import { useProducts } from '../hooks/useProducts'
import { filterProducts } from '../lib/filters'
import type { ProductFilter } from '../lib/filters'

const PAGE_SIZE = 10

export function ProductsPage() {
  const [searchInput, setSearchInput] = useState('')
  const [filter, setFilter] = useState<ProductFilter>('all')
  const [page, setPage] = useState(1)
  const [selectedProduct, setSelectedProduct] = useState<Product | null>(null)

  const debouncedSearch = useDebounce(searchInput.trim(), 400)
  const productsResource = useProducts(debouncedSearch)
  const summaryResource = useInventorySummary()

  const visibleProducts = useMemo(
    () => filterProducts(productsResource.data, filter),
    [productsResource.data, filter],
  )

  const pageCount = Math.max(1, Math.ceil(visibleProducts.length / PAGE_SIZE))
  const currentPage = Math.min(page, pageCount)
  const startIndex = (currentPage - 1) * PAGE_SIZE
  const pageItems = visibleProducts.slice(startIndex, startIndex + PAGE_SIZE)
  const hasFilters = debouncedSearch !== '' || filter !== 'all'

  function handleSearchChange(value: string) {
    setSearchInput(value)
    setPage(1)
  }

  function handleFilterChange(value: ProductFilter) {
    setFilter(value)
    setPage(1)
  }

  function handleAdjusted() {
    setSelectedProduct(null)
    productsResource.reload()
    summaryResource.reload()
  }

  function clearFilters() {
    setSearchInput('')
    setFilter('all')
    setPage(1)
  }

  return (
    <section className="page">
      <header className="page-header">
        <h2>Products</h2>
        <p className="subtitle">Warehouse inventory, stock levels and adjustments.</p>
      </header>

      <SummaryCards
        summary={summaryResource.data}
        loading={summaryResource.status !== 'ready'}
      />

      <ProductToolbar
        search={searchInput}
        onSearchChange={handleSearchChange}
        filter={filter}
        onFilterChange={handleFilterChange}
      />

      {productsResource.status === 'error' ? (
        <section className="panel" role="alert">
          <h2>Could not load products</h2>
          <p>{productsResource.errorMessage}</p>
          <button type="button" className="primary" onClick={productsResource.reload}>
            Retry
          </button>
        </section>
      ) : productsResource.status === 'ready' && visibleProducts.length === 0 ? (
        <section className="panel">
          <h2>No products found</h2>
          <p>
            {hasFilters
              ? 'No products match the current search and filter.'
              : 'There are no products yet.'}
          </p>
          {hasFilters ? (
            <button type="button" className="ghost" onClick={clearFilters}>
              Clear search and filters
            </button>
          ) : null}
        </section>
      ) : (
        <>
          <ProductTable
            products={pageItems}
            status={productsResource.status}
            onAdjust={setSelectedProduct}
          />

          <div className="pagination">
            <span>
              {productsResource.status === 'ready'
                ? `Showing ${startIndex + 1}–${startIndex + pageItems.length} of ${visibleProducts.length}`
                : 'Loading…'}
            </span>
            <div className="pagination-actions">
              <button
                type="button"
                className="ghost"
                disabled={currentPage <= 1}
                onClick={() => setPage(currentPage - 1)}
              >
                Previous
              </button>
              <span>
                Page {currentPage} of {pageCount}
              </span>
              <button
                type="button"
                className="ghost"
                disabled={currentPage >= pageCount}
                onClick={() => setPage(currentPage + 1)}
              >
                Next
              </button>
            </div>
          </div>
        </>
      )}

      {selectedProduct !== null ? (
        <AdjustStockModal
          product={selectedProduct}
          onClose={() => setSelectedProduct(null)}
          onAdjusted={handleAdjusted}
        />
      ) : null}
    </section>
  )
}
