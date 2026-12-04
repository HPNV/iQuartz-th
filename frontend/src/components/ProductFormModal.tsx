import { useState } from 'react'
import type { FormEvent } from 'react'

import { createProduct, updateProduct } from '../api/client'
import type { Product } from '../api/types'
import { describeApiError } from '../lib/apiFailure'
import type { ApiFailure } from '../lib/apiFailure'
import { validateProductForm } from '../lib/productForm'
import type { ProductFormErrors } from '../lib/productForm'

type ProductFormModalProps = {
  mode: 'create' | 'edit'
  product: Product | null
  onClose: () => void
  onSaved: () => void
}

export function ProductFormModal({ mode, product, onClose, onSaved }: ProductFormModalProps) {
  const [sku, setSku] = useState(product === null ? '' : product.sku)
  const [name, setName] = useState(product === null ? '' : product.name)
  const [price, setPrice] = useState(product === null ? '' : String(product.price))
  const [stock, setStock] = useState('')
  const [isActive, setIsActive] = useState(product === null ? true : product.is_active)
  const [errors, setErrors] = useState<ProductFormErrors>({})
  const [failure, setFailure] = useState<ApiFailure | null>(null)
  const [saving, setSaving] = useState(false)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    const validation = validateProductForm({ sku, name, price, stock, isActive }, mode)
    setErrors(validation)
    setFailure(null)
    if (Object.keys(validation).length > 0) {
      return
    }

    setSaving(true)
    try {
      if (mode === 'create') {
        const openingStock = stock.trim() === '' ? 0 : Number(stock.trim())
        await createProduct({
          sku: sku.trim(),
          name: name.trim(),
          price: Number(price.trim()),
          stock: openingStock,
          is_active: isActive,
        })
      } else if (product !== null) {
        await updateProduct(product.id, {
          sku: sku.trim(),
          name: name.trim(),
          price: Number(price.trim()),
          is_active: isActive,
        })
      }
      onSaved()
    } catch (error) {
      setSaving(false)
      setFailure(describeApiError(error))
    }
  }

  return (
    <div className="modal-overlay">
      <div className="modal" role="dialog" aria-modal="true" aria-labelledby="product-form-title">
        <h2 id="product-form-title">{mode === 'create' ? 'New product' : `Edit ${sku}`}</h2>
        <p className="modal-meta">
          {mode === 'create' ? 'Opening stock is recorded as a stock-in movement.' : 'Stock is changed with Adjust stock.'}
        </p>

        <form onSubmit={handleSubmit} noValidate>
          {failure !== null ? (
            <div className="alert" role="alert">
              <p className="alert-title">{failure.message}</p>
              {failure.details.length > 0 ? (
                <ul className="alert-list">
                  {failure.details.map((detail) => (
                    <li key={detail}>{detail}</li>
                  ))}
                </ul>
              ) : null}
            </div>
          ) : null}

          <div className="field">
            <label htmlFor="product-sku">SKU</label>
            <input
              id="product-sku"
              value={sku}
              disabled={saving}
              aria-invalid={errors.sku !== undefined}
              onChange={(event) => setSku(event.target.value)}
            />
            {errors.sku !== undefined ? <span className="field-error">{errors.sku}</span> : null}
          </div>

          <div className="field">
            <label htmlFor="product-name">Name</label>
            <input
              id="product-name"
              value={name}
              disabled={saving}
              aria-invalid={errors.name !== undefined}
              onChange={(event) => setName(event.target.value)}
            />
            {errors.name !== undefined ? <span className="field-error">{errors.name}</span> : null}
          </div>

          <div className="field">
            <label htmlFor="product-price">Price (IDR)</label>
            <input
              id="product-price"
              inputMode="numeric"
              value={price}
              disabled={saving}
              aria-invalid={errors.price !== undefined}
              onChange={(event) => setPrice(event.target.value)}
            />
            {errors.price !== undefined ? <span className="field-error">{errors.price}</span> : null}
          </div>

          {mode === 'create' ? (
            <div className="field">
              <label htmlFor="product-stock">Opening stock (optional)</label>
              <input
                id="product-stock"
                inputMode="numeric"
                value={stock}
                disabled={saving}
                aria-invalid={errors.stock !== undefined}
                onChange={(event) => setStock(event.target.value)}
              />
              {errors.stock !== undefined ? <span className="field-error">{errors.stock}</span> : null}
            </div>
          ) : null}

          <div className="field checkbox-field">
            <label htmlFor="product-active">
              <input
                id="product-active"
                type="checkbox"
                checked={isActive}
                disabled={saving}
                onChange={(event) => setIsActive(event.target.checked)}
              />
              Active
            </label>
          </div>

          <div className="modal-actions">
            <button type="button" className="ghost" onClick={onClose} disabled={saving}>
              Cancel
            </button>
            <button type="submit" className="primary" disabled={saving}>
              {saving ? 'Saving…' : mode === 'create' ? 'Create product' : 'Save changes'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
