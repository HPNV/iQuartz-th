import { useCallback, useState } from 'react'

import { cancelOrder, fetchOrder } from '../api/client'
import type { Order } from '../api/types'
import { useApiResource } from '../hooks/useApiResource'
import { describeApiError } from '../lib/apiFailure'
import { formatCurrency, formatDateTime } from '../lib/format'

type OrderDetailPageProps = {
  orderId: number
  onBackToProducts: () => void
  onNewOrder: () => void
}

export function OrderDetailPage({ orderId, onBackToProducts, onNewOrder }: OrderDetailPageProps) {
  const loader = useCallback((signal: AbortSignal) => fetchOrder(orderId, signal), [orderId])
  const resource = useApiResource<Order | null>(loader, null, 'Could not load this order.')

  const [updated, setUpdated] = useState<Order | null>(null)
  const [confirming, setConfirming] = useState(false)
  const [cancelling, setCancelling] = useState(false)
  const [failure, setFailure] = useState('')

  const order = updated ?? resource.data

  async function handleCancel() {
    setCancelling(true)
    setFailure('')

    try {
      const cancelled = await cancelOrder(orderId)
      setUpdated(cancelled)
      setConfirming(false)
    } catch (error) {
      setFailure(describeApiError(error).message)
    } finally {
      setCancelling(false)
    }
  }

  if (resource.status === 'error') {
    return (
      <section className="page">
        <div className="panel" role="alert">
          <h2>Could not load order #{orderId}</h2>
          <p>{resource.errorMessage}</p>
          <button type="button" className="primary" onClick={resource.reload}>
            Retry
          </button>
        </div>
      </section>
    )
  }

  if (order === null) {
    return (
      <section className="page">
        <div className="panel">
          <h2>Loading order #{orderId}…</h2>
        </div>
      </section>
    )
  }

  const cancelled = order.status === 'CANCELLED'

  return (
    <section className="page">
      <header className="page-header order-header">
        <div>
          <h2>Order #{order.id}</h2>
          <p className="subtitle">{order.customer}</p>
        </div>
        <span className={cancelled ? 'badge inactive' : 'badge active'}>{order.status}</span>
      </header>

      <div className="detail-grid">
        <div className="card">
          <p className="card-label">Created</p>
          <p className="card-value small">{formatDateTime(order.created_at)}</p>
        </div>
        <div className="card">
          <p className="card-label">Status</p>
          <p className="card-value small">{cancelled ? 'Cancelled' : 'Created'}</p>
        </div>
        <div className="card">
          <p className="card-label">Total</p>
          <p className="card-value small">{formatCurrency(order.total)}</p>
        </div>
      </div>

      <div className="table-wrap">
        <table>
          <thead>
            <tr>
              <th scope="col">SKU</th>
              <th scope="col">Qty</th>
              <th scope="col">Unit price</th>
              <th scope="col">Line total</th>
            </tr>
          </thead>
          <tbody>
            {order.items.map((item) => (
              <tr key={item.id}>
                <td className="mono">{item.sku}</td>
                <td>{item.qty}</td>
                <td>{formatCurrency(item.unit_price)}</td>
                <td>{formatCurrency(item.unit_price * item.qty)}</td>
              </tr>
            ))}
            <tr className="total-row">
              <td colSpan={3}>Total (computed by the server)</td>
              <td>{formatCurrency(order.total)}</td>
            </tr>
          </tbody>
        </table>
      </div>

      {failure !== '' ? (
        <p className="alert" role="alert">
          {failure}
        </p>
      ) : null}

      {cancelled ? (
        <p className="hint order-note">
          This order was cancelled on {formatDateTime(order.cancelled_at ?? order.created_at)}. The stock has
          been restored — open the products page to see the new levels.
        </p>
      ) : null}

      {!cancelled && confirming ? (
        <div className="confirm" role="alertdialog" aria-label="Confirm cancellation">
          <span>Cancel order #{order.id}? The stock for every item will be restored.</span>
          <div className="confirm-actions">
            <button type="button" className="danger" onClick={handleCancel} disabled={cancelling}>
              {cancelling ? 'Cancelling…' : 'Confirm cancel'}
            </button>
            <button
              type="button"
              className="ghost"
              onClick={() => setConfirming(false)}
              disabled={cancelling}
            >
              Keep order
            </button>
          </div>
        </div>
      ) : null}

      <div className="actions-row">
        {!cancelled && !confirming ? (
          <button type="button" className="danger" onClick={() => setConfirming(true)}>
            Cancel order
          </button>
        ) : null}
        <button type="button" className="ghost" onClick={onBackToProducts}>
          Back to products
        </button>
        <button type="button" className="ghost" onClick={onNewOrder}>
          New order
        </button>
      </div>
    </section>
  )
}
