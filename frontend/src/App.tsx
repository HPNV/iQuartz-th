import { useState } from 'react'

import { OrderCreatePage } from './pages/OrderCreatePage'
import { OrderDetailPage } from './pages/OrderDetailPage'
import { ProductsPage } from './pages/ProductsPage'

type View =
  | { name: 'products' }
  | { name: 'new-order' }
  | { name: 'order'; orderId: number }

export default function App() {
  const [view, setView] = useState<View>({ name: 'products' })

  const onProducts = view.name === 'products'
  const onOrder = !onProducts

  return (
    <div className="app">
      <header className="app-header">
        <h1 className="brand">StockFlow</h1>
        <nav className="nav" aria-label="Main">
          <button
            type="button"
            aria-current={onProducts ? 'page' : undefined}
            onClick={() => setView({ name: 'products' })}
          >
            Products
          </button>
          <button
            type="button"
            aria-current={onOrder ? 'page' : undefined}
            onClick={() => setView({ name: 'new-order' })}
          >
            New order
          </button>
        </nav>
      </header>

      <main>
        {view.name === 'products' ? <ProductsPage /> : null}
        {view.name === 'new-order' ? (
          <OrderCreatePage onCreated={(orderId) => setView({ name: 'order', orderId })} />
        ) : null}
        {view.name === 'order' ? (
          <OrderDetailPage
            orderId={view.orderId}
            onBackToProducts={() => setView({ name: 'products' })}
            onNewOrder={() => setView({ name: 'new-order' })}
          />
        ) : null}
      </main>
    </div>
  )
}
