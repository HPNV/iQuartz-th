export type Product = {
  id: number
  sku: string
  name: string
  price: number
  stock: number
  is_active: boolean
  created_at: string
  last_movement_at: string | null
}

export type ProductListResponse = {
  data: Product[]
  page: number
  limit: number
  total: number
}

export type StockDirection = 'in' | 'out'

export type StockMovement = {
  id: number
  product_id: number
  type: StockDirection
  qty: number
  note: string | null
  created_at: string
}

export type StockAdjustmentResult = {
  product: Product
  movement: StockMovement
}

export type StockAdjustmentResponse = {
  data: StockAdjustmentResult
}

export type ApiErrorBody = {
  code: string
  message?: string
  available?: number
  sku?: string
}

export type ApiErrorEnvelope = {
  error: ApiErrorBody
}

export type OrderStatus = 'CREATED' | 'CANCELLED'

export type OrderItem = {
  id: number
  order_id: number
  sku: string
  qty: number
  unit_price: number
}

export type Order = {
  id: number
  customer: string
  status: OrderStatus
  total: number
  created_at: string
  cancelled_at: string | null
  items: OrderItem[]
}

export type OrderResponse = {
  data: Order
}

export type CreateOrderInput = {
  customer: string
  items: Array<{ sku: string; qty: number }>
}

export type OrderListResponse = {
  data: Order[]
  page: number
  limit: number
  total: number
}

export type ProductResponse = {
  data: Product
}

export type CreateProductInput = {
  sku: string
  name: string
  price: number
  stock?: number
  is_active?: boolean
}

export type UpdateProductInput = {
  sku?: string
  name?: string
  price?: number
  is_active?: boolean
}
