import { useCallback } from 'react'

import { fetchAllProducts } from '../api/client'
import { summarizeProducts } from '../lib/summary'
import type { InventorySummary } from '../lib/summary'
import { useApiResource } from './useApiResource'
import type { ApiResource } from './useApiResource'

const EMPTY_SUMMARY: InventorySummary = {
  totalProducts: 0,
  activeProducts: 0,
  stockValue: 0,
  lowStockCount: 0,
}

export function useInventorySummary(): ApiResource<InventorySummary> {
  const loader = useCallback(async (signal: AbortSignal) => {
    const products = await fetchAllProducts('', signal)
    return summarizeProducts(products)
  }, [])

  return useApiResource<InventorySummary>(
    loader,
    EMPTY_SUMMARY,
    'Could not load the inventory summary.',
    'summary',
  )
}
