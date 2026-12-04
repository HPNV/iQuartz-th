import { useCallback } from 'react'

import { fetchAllProducts } from '../api/client'
import type { Product } from '../api/types'
import { useApiResource } from './useApiResource'
import type { ApiResource } from './useApiResource'

const EMPTY_PRODUCTS: Product[] = []

export function useProducts(search: string): ApiResource<Product[]> {
  const loader = useCallback(
    (signal: AbortSignal) => fetchAllProducts(search, signal),
    [search],
  )

  return useApiResource<Product[]>(loader, EMPTY_PRODUCTS, 'Could not load products.', search)
}
