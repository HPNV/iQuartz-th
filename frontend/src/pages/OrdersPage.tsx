import { useState } from 'react'
import type { FormEvent } from 'react'

import { useOrders } from '../hooks/useOrders'
import { formatCurrency, formatDateTime } from '../lib/format'
import { parseQuantity } from '../lib/orderDraft'

const PAGE_SIZE = 10

type OrdersPageProps = {
  onOpenOrder: (orderId: number) => void
  onNewOrder: () => void
}

export function OrdersPage({ onOpenOrder, onNewOrder }: OrdersPageProps) {
  const [page, setPage] = useState(1)
  const [jumpValue, setJumpValue] = useState('')
  const [jumpError, setJumpError] = useState('')

  const resource = useOrders(page, PAGE_SIZE)
  const orders = resource.data.data
  const total = resource.data.total
  const pageCount = Math.max(1, Math.ceil(total / PAGE_SIZE))

  function handleJump(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    const orderId = parseQuantity(jumpValue)
    if (orderId === null) {
      setJumpError('Enter a whole order number above 0')
      return
    }

    setJumpError('')
    onOpenOrder(orderId)
  }

  return (
    <section className="page">
      <header className="page-header">
        <h2>Orders</h2>
        <p className="subtitle">Every sales order, newest first.</p>
      </header>

      <form className="jump-form" onSubmit={handleJump} noValidate>
        <div className="field">
          <label htmlFor="jump-order">Open order by number</label>
          <input
            id="jump-order"
            inputMode="numeric"
            value={jumpValue}
            onChange={(event) => setJumpValue(event.target.value)}
          />
        </div>
        <button type="submit" className="ghost">
          Open order
        </button>
        <button type="button" className="primary" onClick={onNewOrder}>
          New order
        </button>
        {jumpError !== '' ? <span className="field-error">{jumpError}</span> : null}
      </form>

      {resource.status === 'error' ? (
        <div className="panel" role="alert">
          <h2>Could not load orders</h2>
          <p>{resource.errorMessage}</p>
          <button type="button" className="primary" onClick={resource.reload}>
            Retry
          </button>
        </div>
      ) : (
        <>
          <div className="table-wrap">
            <table aria-busy={resource.status === 'loading'}>
              <thead>
                <tr>
                  <th scope="col">Order</th>
                  <th scope="col">Customer</th>
                  <th scope="col">Status</th>
                  <th scope="col">Items</th>
                  <th scope="col">Total</th>
                  <th scope="col">Created</th>
                  <th scope="col">Actions</th>
                </tr>
              </thead>
              <tbody>
                {resource.status === 'loading' ? (
                  <tr>
                    <td colSpan={7}>Loading…</td>
                  </tr>
                ) : orders.length === 0 ? (
                  <tr>
                    <td colSpan={7}>No orders yet.</td>
                  </tr>
                ) : (
                  orders.map((order) => (
                    <tr key={order.id}>
                      <td className="mono">#{order.id}</td>
                      <td>{order.customer}</td>
                      <td>
                        <span className={order.status === 'CREATED' ? 'badge active' : 'badge inactive'}>
                          {order.status}
                        </span>
                      </td>
                      <td>{order.items.length}</td>
                      <td>{formatCurrency(order.total)}</td>
                      <td className="muted">{formatDateTime(order.created_at)}</td>
                      <td>
                        <button type="button" className="ghost" onClick={() => onOpenOrder(order.id)}>
                          Open
                        </button>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>

          <div className="pagination">
            <span>
              {resource.status === 'ready'
                ? `${total} order${total === 1 ? '' : 's'}`
                : 'Loading…'}
            </span>
            <div className="pagination-actions">
              <button
                type="button"
                className="ghost"
                disabled={page <= 1}
                onClick={() => setPage(page - 1)}
              >
                Previous
              </button>
              <span>
                Page {page} of {pageCount}
              </span>
              <button
                type="button"
                className="ghost"
                disabled={page >= pageCount}
                onClick={() => setPage(page + 1)}
              >
                Next
              </button>
            </div>
          </div>
        </>
      )}
    </section>
  )
}
