import { useState } from 'react'
import { useDispatch, useSelector } from 'react-redux'
import type { RootState } from '../store'
import { logout } from '../store/authSlice'
import { addTrade } from '../store/tradesSlice'
import { useWebSocket } from '../hooks/useWebSocket'
import StockList from '../components/StockList'
import OrderForm from '../components/OrderForm'
import OrderBook from '../components/OrderBook'
import ChainExplorer from '../components/ChainExplorer'
import TradeFeed from '../components/TradeFeed'
import PortfolioView from '../components/PortfolioView'

const DEFAULT_SYMBOL = 'AAPL'

export default function Dashboard() {
  const dispatch = useDispatch()
  const user = useSelector((s: RootState) => s.auth.user)
  const [tab, setTab] = useState<'market' | 'trade' | 'portfolio' | 'chain'>('market')
  const [selectedSymbol, setSelectedSymbol] = useState(DEFAULT_SYMBOL)

  useWebSocket((msg) => {
    try {
      const data = JSON.parse(msg)
      if (data.type === 'trade' && data.data) dispatch(addTrade(data.data))
    } catch {
      // ignore
    }
  })

  const tabs = [
    { id: 'market' as const, label: 'Market' },
    { id: 'trade' as const, label: 'Trade' },
    { id: 'portfolio' as const, label: 'Portfolio' },
    { id: 'chain' as const, label: 'Blockchain' },
  ]

  return (
    <div className="min-h-screen">
      <header className="sticky top-0 z-10 border-b border-surface-border bg-surface/95 backdrop-blur">
        <div className="mx-auto flex h-14 max-w-7xl items-center justify-between px-4">
          <h1 className="text-lg font-semibold text-white">Stock Brokerage</h1>
          <div className="flex items-center gap-4">
            <span className="text-sm text-gray-400">
              {user?.wallet_address?.slice(0, 6)}…{user?.wallet_address?.slice(-4)}
            </span>
            <button
              type="button"
              onClick={() => dispatch(logout())}
              className="text-sm text-gray-400 hover:text-white"
            >
              Disconnect
            </button>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-7xl p-4">
        <div className="mb-4 flex gap-2">
          {tabs.map((t) => (
            <button
              key={t.id}
              type="button"
              onClick={() => setTab(t.id)}
              className={`rounded-lg px-4 py-2 text-sm font-medium ${tab === t.id ? 'bg-surface-card text-white' : 'text-gray-400 hover:text-white'}`}
            >
              {t.label}
            </button>
          ))}
        </div>

        {tab === 'market' && (
          <div className="grid gap-4 lg:grid-cols-2">
            <StockList selectedSymbol={selectedSymbol} onSelectSymbol={setSelectedSymbol} />
            <div className="rounded-xl border border-surface-border bg-surface-card p-4">
              <h2 className="mb-2 text-lg font-medium text-white">Selected: {selectedSymbol}</h2>
              <p className="text-gray-400">Go to <button type="button" onClick={() => setTab('trade')} className="text-accent-blue underline">Trade</button> to place orders for this symbol.</p>
            </div>
          </div>
        )}

        {tab === 'trade' && (
          <div className="grid gap-4 lg:grid-cols-3">
            <div className="lg:col-span-2 space-y-4">
              <StockList selectedSymbol={selectedSymbol} onSelectSymbol={setSelectedSymbol} />
              <OrderBook symbol={selectedSymbol} />
              <OrderForm symbol={selectedSymbol} userId={user?.id ?? ''} />
            </div>
            <div>
              <TradeFeed />
            </div>
          </div>
        )}

        {tab === 'portfolio' && (
          <PortfolioView userId={user?.id ?? ''} />
        )}

        {tab === 'chain' && <ChainExplorer />}
      </main>
    </div>
  )
}
