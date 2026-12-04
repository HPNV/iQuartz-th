import { useCallback } from 'react'

import { fetchOrders } from '../api/client'
import type { OrderListResponse } from '../api/types'
import { useApiResource } from './useApiResource'
import type { ApiResource } from './useApiResource'

const EMPTY_PAGE: OrderListResponse = { data: [], page: 1, limit: 10, total: 0 }

export function useOrders(page: number, limit: number): ApiResource<OrderListResponse> {
  const loader = useCallback(
    (signal: AbortSignal) => fetchOrders({ page, limit, signal }),
    [page, limit],
  )

  return useApiResource<OrderListResponse>(
    loader,
    EMPTY_PAGE,
    'Could not load orders.',
    `${page}#${limit}`,
  )
}
