import type { Product } from '../api/types'
import type { LoadStatus } from '../hooks/useApiResource'
import { LOW_STOCK_THRESHOLD } from '../lib/filters'
import { formatCurrency, formatRelativeTime } from '../lib/format'

const SKELETON_ROWS = 5
const SKELETON_CELLS = 7

type ProductTableProps = {
  products: Product[]
  status: LoadStatus
  onAdjust: (product: Product) => void
  onEdit: (product: Product) => void
  onDelete: (product: Product) => void
}

export function ProductTable({ products, status, onAdjust, onEdit, onDelete }: ProductTableProps) {
  const loading = status === 'loading'

  return (
    <div className="table-wrap">
      <table aria-busy={loading}>
        <thead>
          <tr>
            <th scope="col">SKU</th>
            <th scope="col">Name</th>
            <th scope="col">Price</th>
            <th scope="col">Stock</th>
            <th scope="col">Status</th>
            <th scope="col">Last movement</th>
            <th scope="col">Actions</th>
          </tr>
        </thead>
        <tbody>
          {loading
            ? Array.from({ length: SKELETON_ROWS }, (_, rowIndex) => (
                <tr className="skeleton-row" key={rowIndex} aria-hidden="true">
                  {Array.from({ length: SKELETON_CELLS }, (_, cellIndex) => (
                    <td key={cellIndex}>
                      <span />
                    </td>
                  ))}
                </tr>
              ))
            : products.map((product) => {
                const isLowStock = product.stock <= LOW_STOCK_THRESHOLD

                return (
                  <tr key={product.id}>
                    <td className="mono">{product.sku}</td>
                    <td>{product.name}</td>
                    <td>{formatCurrency(product.price)}</td>
                    <td className={isLowStock ? 'stock low' : 'stock'}>
                      {product.stock}
                      {isLowStock ? <span className="low-tag">low</span> : null}
                    </td>
                    <td>
                      <span className={product.is_active ? 'badge active' : 'badge inactive'}>
                        {product.is_active ? 'Active' : 'Inactive'}
                      </span>
                    </td>
                    <td className="muted">{formatRelativeTime(product.last_movement_at)}</td>
                    <td>
                      <div className="row-actions">
                        <button type="button" className="ghost" onClick={() => onAdjust(product)}>
                          Adjust stock
                        </button>
                        <button type="button" className="ghost" onClick={() => onEdit(product)}>
                          Edit
                        </button>
                        <button type="button" className="ghost" onClick={() => onDelete(product)}>
                          Delete
                        </button>
                      </div>
                    </td>
                  </tr>
                )
              })}
        </tbody>
      </table>
    </div>
  )
}
