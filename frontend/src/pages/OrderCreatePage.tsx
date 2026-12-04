import { useMemo, useState } from 'react'
import type { FormEvent } from 'react'

import { createOrder } from '../api/client'
import { useProducts } from '../hooks/useProducts'
import { describeApiError } from '../lib/apiFailure'
import type { ApiFailure } from '../lib/apiFailure'
import { formatCurrency } from '../lib/format'
import { estimateTotal, parseQuantity, validateOrderDraft } from '../lib/orderDraft'
import type { OrderDraftErrors, OrderDraftItem } from '../lib/orderDraft'

type OrderCreatePageProps = {
  onCreated: (orderId: number) => void
}

const MAX_LINES = 20

export function OrderCreatePage({ onCreated }: OrderCreatePageProps) {
  const productsResource = useProducts('')
  const products = productsResource.data

  const [customer, setCustomer] = useState('')
  const [items, setItems] = useState<OrderDraftItem[]>([])
  const [sku, setSku] = useState('')
  const [qty, setQty] = useState('')
  const [pickerError, setPickerError] = useState('')
  const [errors, setErrors] = useState<OrderDraftErrors>({})
  const [failure, setFailure] = useState<ApiFailure | null>(null)
  const [saving, setSaving] = useState(false)

  const stockBySku = useMemo(
    () => new Map(products.map((product) => [product.sku, product.stock])),
    [products],
  )
  const priceBySku = useMemo(
    () => new Map(products.map((product) => [product.sku, product.price])),
    [products],
  )
  const estimated = estimateTotal(items, products)

  function handleAddItem() {
    setPickerError('')
    const selectedSku = sku.trim()

    if (selectedSku === '') {
      setPickerError('Choose a product first')
      return
    }
    if (parseQuantity(qty) === null) {
      setPickerError('Quantity must be a whole number greater than 0')
      return
    }
    if (items.some((item) => item.sku === selectedSku)) {
      setPickerError(`${selectedSku} is already in this order`)
      return
    }
    if (items.length >= MAX_LINES) {
      setPickerError(`An order can hold at most ${MAX_LINES} lines`)
      return
    }

    setItems([...items, { sku: selectedSku, qty: qty.trim() }])
    setSku('')
    setQty('')
  }

  function handleRemoveItem(targetSku: string) {
    setItems(items.filter((item) => item.sku !== targetSku))
    if (failure?.sku === targetSku) {
      setFailure(null)
    }
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    const validation = validateOrderDraft({ customer, items })
    setErrors(validation)
    setFailure(null)
    if (Object.keys(validation).length > 0) {
      return
    }

    setSaving(true)
    try {
      const order = await createOrder({
        customer: customer.trim(),
        items: items.map((item) => ({ sku: item.sku, qty: Number(item.qty.trim()) })),
      })
      onCreated(order.id)
    } catch (error) {
      setSaving(false)
      setFailure(describeApiError(error))
    }
  }

  return (
    <section className="page">
      <header className="page-header">
        <h2>New order</h2>
        <p className="subtitle">Pick a customer, add products and the server computes the total.</p>
      </header>

      {productsResource.status === 'error' ? (
        <div className="panel" role="alert">
          <h2>Could not load products</h2>
          <p>{productsResource.errorMessage}</p>
          <button type="button" className="primary" onClick={productsResource.reload}>
            Retry
          </button>
        </div>
      ) : (
        <form className="card-block" onSubmit={handleSubmit} noValidate>
          <div className="field">
            <label htmlFor="order-customer">Customer</label>
            <input
              id="order-customer"
              value={customer}
              disabled={saving}
              aria-invalid={errors.customer !== undefined}
              onChange={(event) => setCustomer(event.target.value)}
            />
            {errors.customer !== undefined ? (
              <span className="field-error">{errors.customer}</span>
            ) : null}
          </div>

          <div className="picker">
            <div className="field">
              <label htmlFor="order-sku">Product</label>
              <select
                id="order-sku"
                value={sku}
                disabled={saving || productsResource.status !== 'ready'}
                onChange={(event) => setSku(event.target.value)}
              >
                <option value="">
                  {productsResource.status === 'ready' ? 'Select a product' : 'Loading products…'}
                </option>
                {products.map((product) => (
                  <option key={product.sku} value={product.sku}>
                    {product.sku} — {product.name} ({product.stock} in stock)
                  </option>
                ))}
              </select>
            </div>

            <div className="field field-qty">
              <label htmlFor="order-qty">Quantity</label>
              <input
                id="order-qty"
                inputMode="numeric"
                value={qty}
                disabled={saving}
                onChange={(event) => setQty(event.target.value)}
              />
            </div>

            <button type="button" className="ghost add-item" onClick={handleAddItem} disabled={saving}>
              Add item
            </button>
          </div>

          {pickerError !== '' ? (
            <p className="field-error picker-error" role="alert">
              {pickerError}
            </p>
          ) : null}

          {items.length === 0 ? (
            <p className="hint">No items yet. Add at least one product.</p>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th scope="col">SKU</th>
                    <th scope="col">Qty</th>
                    <th scope="col">Unit price</th>
                    <th scope="col">In stock</th>
                    <th scope="col">Line total</th>
                    <th scope="col"> </th>
                  </tr>
                </thead>
                <tbody>
                  {items.map((item) => {
                    const price = priceBySku.get(item.sku) ?? 0
                    const lineQty = parseQuantity(item.qty) ?? 0
                    const isOffender = failure?.sku === item.sku

                    return (
                      <tr key={item.sku} className={isOffender ? 'line-invalid' : undefined}>
                        <td className="mono">{item.sku}</td>
                        <td>{item.qty}</td>
                        <td>{formatCurrency(price)}</td>
                        <td>{stockBySku.get(item.sku) ?? 0}</td>
                        <td>{formatCurrency(price * lineQty)}</td>
                        <td>
                          <button
                            type="button"
                            className="ghost"
                            disabled={saving}
                            onClick={() => handleRemoveItem(item.sku)}
                          >
                            Remove
                          </button>
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          )}

          {errors.items !== undefined ? (
            <p className="field-error" role="alert">
              {errors.items}
            </p>
          ) : null}

          {failure !== null ? (
            <div className="alert" role="alert">
              {failure.sku !== null && failure.available !== null ? (
                <p className="alert-title">
                  {failure.sku} only has {failure.available} in stock.
                </p>
              ) : (
                <p className="alert-title">{failure.message}</p>
              )}
              {failure.details.length > 0 ? (
                <ul className="alert-list">
                  {failure.details.map((detail) => (
                    <li key={detail}>{detail}</li>
                  ))}
                </ul>
              ) : null}
            </div>
          ) : null}

          <div className="form-footer">
            <p className="hint">Estimated total: {formatCurrency(estimated)}</p>
            <button type="submit" className="primary" disabled={saving}>
              {saving ? 'Creating…' : 'Create order'}
            </button>
          </div>
        </form>
      )}
    </section>
  )
}
