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
