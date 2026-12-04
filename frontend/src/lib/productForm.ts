export type ProductFormValues = {
  sku: string
  name: string
  price: string
  stock: string
  isActive: boolean
}

export type ProductFormErrors = {
  sku?: string
  name?: string
  price?: string
  stock?: string
}

export function validateProductForm(
  values: ProductFormValues,
  mode: 'create' | 'edit',
): ProductFormErrors {
  const errors: ProductFormErrors = {}

  if (values.sku.trim() === '') {
    errors.sku = 'SKU is required'
  }
  if (values.name.trim() === '') {
    errors.name = 'Name is required'
  }

  const price = values.price.trim()
  if (price === '') {
    errors.price = 'Price is required'
  } else if (!/^\d+$/.test(price)) {
    errors.price = 'Price must be a whole number in IDR'
  }

  if (mode === 'create') {
    const stock = values.stock.trim()
    if (stock !== '' && !/^\d+$/.test(stock)) {
      errors.stock = 'Opening stock must be a whole number'
    }
  }

  return errors
}
