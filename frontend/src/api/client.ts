import type {
  ApiErrorEnvelope,
  CreateOrderInput,
  CreateProductInput,
  Order,
  OrderListResponse,
  OrderResponse,
  Product,
  ProductListResponse,
  ProductResponse,
  StockAdjustmentResponse,
  StockDirection,
  UpdateProductInput,
} from './types'

const BASE_PATH = '/api'
const PAGE_LIMIT = 100
const MAX_PAGES = 50

export class ApiError extends Error {
  status: number
  code: string
  details: Record<string, unknown>

  constructor(status: number, code: string, message: string, details: Record<string, unknown> = {}) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.details = details
  }

  availableQuantity(): number | null {
    const value = this.details.available
    return typeof value === 'number' ? value : null
  }
}

function apiKey(): string {
  return import.meta.env.VITE_API_KEY ?? ''
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers)
  headers.set('X-API-Key', apiKey())
  if (init.body !== undefined) {
    headers.set('Content-Type', 'application/json')
  }

  let response: Response
  try {
    response = await fetch(`${BASE_PATH}${path}`, { ...init, headers })
  } catch {
    throw new ApiError(0, 'NETWORK_ERROR', 'Cannot reach the API. Check that the backend is running.')
  }

  if (response.status === 204) {
    return undefined as T
  }

  const body: unknown = await response.json().catch(() => null)

  if (!response.ok) {
    const envelope = body as ApiErrorEnvelope | null
    const errorBody = envelope?.error
    const code = typeof errorBody?.code === 'string' ? errorBody.code : 'HTTP_ERROR'
    const message =
      typeof errorBody?.message === 'string'
        ? errorBody.message
        : `Request failed with status ${response.status}`

    const details: Record<string, unknown> = {}
    if (errorBody !== undefined) {
      for (const [key, value] of Object.entries(errorBody)) {
        if (key === 'code' || key === 'message') continue
        details[key] = value
      }
    }

    throw new ApiError(response.status, code, message, details)
  }

  return body as T
}

export async function fetchProductPage(params: {
  search: string
  page: number
  limit: number
  signal?: AbortSignal
}): Promise<ProductListResponse> {
  const query = new URLSearchParams()
  if (params.search !== '') {
    query.set('search', params.search)
  }
  query.set('page', String(params.page))
  query.set('limit', String(params.limit))

  return request<ProductListResponse>(`/products?${query.toString()}`, { signal: params.signal })
}

export async function fetchAllProducts(search = '', signal?: AbortSignal): Promise<Product[]> {
  const products: Product[] = []
  let page = 1
  let total = 0

  do {
    const response = await fetchProductPage({ search, page, limit: PAGE_LIMIT, signal })
    products.push(...response.data)
    total = response.total
    if (response.data.length === 0) break
    page += 1
  } while (products.length < total && page <= MAX_PAGES)

  return products
}

export async function adjustProductStock(
  productId: number,
  input: { type: StockDirection; qty: number; note?: string },
  signal?: AbortSignal,
): Promise<StockAdjustmentResponse> {
  return request<StockAdjustmentResponse>(`/products/${productId}/stock`, {
    method: 'POST',
    body: JSON.stringify(input),
    signal,
  })
}

export async function fetchOrder(orderId: number, signal?: AbortSignal): Promise<Order> {
  const response = await request<OrderResponse>(`/orders/${orderId}`, { signal })
  return response.data
}

export async function createOrder(input: CreateOrderInput, signal?: AbortSignal): Promise<Order> {
  const response = await request<OrderResponse>('/orders', {
    method: 'POST',
    body: JSON.stringify(input),
    signal,
  })
  return response.data
}

export async function cancelOrder(orderId: number, signal?: AbortSignal): Promise<Order> {
  const response = await request<OrderResponse>(`/orders/${orderId}/cancel`, {
    method: 'POST',
    signal,
  })
  return response.data
}

export async function fetchOrders(params: {
  page: number
  limit: number
  signal?: AbortSignal
}): Promise<OrderListResponse> {
  const query = new URLSearchParams({
    page: String(params.page),
    limit: String(params.limit),
  })

  return request<OrderListResponse>(`/orders?${query.toString()}`, { signal: params.signal })
}

export async function createProduct(
  input: CreateProductInput,
  signal?: AbortSignal,
): Promise<Product> {
  const response = await request<ProductResponse>('/products', {
    method: 'POST',
    body: JSON.stringify(input),
    signal,
  })
  return response.data
}

export async function updateProduct(
  productId: number,
  input: UpdateProductInput,
  signal?: AbortSignal,
): Promise<Product> {
  const response = await request<ProductResponse>(`/products/${productId}`, {
    method: 'PUT',
    body: JSON.stringify(input),
    signal,
  })
  return response.data
}

export async function deleteProduct(productId: number, signal?: AbortSignal): Promise<void> {
  await request<void>(`/products/${productId}`, { method: 'DELETE', signal })
}
