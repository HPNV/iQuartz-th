import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'

import { adjustProductStock, ApiError } from '../api/client'
import type { Product, StockDirection } from '../api/types'
import { hasFormErrors, validateStockForm } from '../lib/validation'
import type { StockFormErrors } from '../lib/validation'

type AdjustStockModalProps = {
  product: Product
  onClose: () => void
  onAdjusted: () => void
}

export function AdjustStockModal({ product, onClose, onAdjusted }: AdjustStockModalProps) {
  const [type, setType] = useState<StockDirection>('in')
  const [qty, setQty] = useState('')
  const [note, setNote] = useState('')
  const [errors, setErrors] = useState<StockFormErrors>({})
  const [submitError, setSubmitError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape' && !saving) {
        onClose()
      }
    }

    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [onClose, saving])

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    const formErrors = validateStockForm({ type, qty, note })
    setErrors(formErrors)
    if (hasFormErrors(formErrors)) {
      return
    }

    setSaving(true)
    setSubmitError('')

    try {
      await adjustProductStock(product.id, { type, qty: Number(qty.trim()), note: note.trim() })
      onAdjusted()
    } catch (error) {
      setSaving(false)

      if (error instanceof ApiError) {
        const available = error.availableQuantity()
        if (error.code === 'INSUFFICIENT_STOCK' && available !== null) {
          setSubmitError(`Not enough stock. Only ${available} available.`)
        } else {
          setSubmitError(error.message)
        }
        return
      }

      setSubmitError('Could not save the adjustment. Please try again.')
    }
  }

  return (
    <div className="modal-overlay">
      <div className="modal" role="dialog" aria-modal="true" aria-labelledby="adjust-stock-title">
        <h2 id="adjust-stock-title">Adjust stock</h2>
        <p className="modal-subtitle">
          {product.sku} — {product.name}
        </p>
        <p className="modal-meta">Current stock: {product.stock}</p>

        <form onSubmit={handleSubmit} noValidate>
          {submitError !== '' ? (
            <p className="alert" role="alert">
              {submitError}
            </p>
          ) : null}

          <div className="field">
            <label htmlFor="stock-direction">Direction</label>
            <select
              id="stock-direction"
              value={type}
              disabled={saving}
              onChange={(event) => setType(event.target.value === 'out' ? 'out' : 'in')}
            >
              <option value="in">Stock in</option>
              <option value="out">Stock out</option>
            </select>
          </div>

          <div className="field">
            <label htmlFor="stock-qty">Quantity</label>
            <input
              id="stock-qty"
              inputMode="numeric"
              autoFocus
              value={qty}
              disabled={saving}
              aria-invalid={errors.qty !== undefined}
              aria-describedby={errors.qty !== undefined ? 'stock-qty-error' : undefined}
              onChange={(event) => setQty(event.target.value)}
            />
            {errors.qty !== undefined ? (
              <span className="field-error" id="stock-qty-error">
                {errors.qty}
              </span>
            ) : null}
          </div>

          <div className="field">
            <label htmlFor="stock-note">Note (optional)</label>
            <textarea
              id="stock-note"
              rows={3}
              value={note}
              disabled={saving}
              onChange={(event) => setNote(event.target.value)}
            />
            {errors.note !== undefined ? <span className="field-error">{errors.note}</span> : null}
          </div>

          <div className="modal-actions">
            <button type="button" className="ghost" onClick={onClose} disabled={saving}>
              Cancel
            </button>
            <button type="submit" className="primary" disabled={saving}>
              {saving ? 'Saving…' : 'Save adjustment'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
