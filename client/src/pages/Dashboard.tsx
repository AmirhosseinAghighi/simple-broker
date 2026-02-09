import { useState } from 'react'
import { useDispatch, useSelector } from 'react-redux'
import type { RootState } from '../store'
import { logout } from '../store/authSlice'
import { addTrade } from '../store/tradesSlice'
import { useWebSocket } from '../hooks/useWebSocket'
import OrderForm from '../components/OrderForm'
import OrderBook from '../components/OrderBook'
import ChainExplorer from '../components/ChainExplorer'
import TradeFeed from '../components/TradeFeed'

const SYMBOL = 'AAPL'

export default function Dashboard() {
  const dispatch = useDispatch()
  const user = useSelector((s: RootState) => s.auth.user)
  const [tab, setTab] = useState<'trade' | 'chain'>('trade')

  useWebSocket((msg) => {
    try {
      const data = JSON.parse(msg)
      if (data.type === 'trade' && data.data) dispatch(addTrade(data.data))
    } catch {
      // ignore
    }
  })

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
          <button
            type="button"
            onClick={() => setTab('trade')}
            className={`rounded-lg px-4 py-2 text-sm font-medium ${tab === 'trade' ? 'bg-surface-card text-white' : 'text-gray-400 hover:text-white'}`}
          >
            Trade
          </button>
          <button
            type="button"
            onClick={() => setTab('chain')}
            className={`rounded-lg px-4 py-2 text-sm font-medium ${tab === 'chain' ? 'bg-surface-card text-white' : 'text-gray-400 hover:text-white'}`}
          >
            Blockchain Explorer
          </button>
        </div>

        {tab === 'trade' && (
          <div className="grid gap-4 lg:grid-cols-3">
            <div className="lg:col-span-2 space-y-4">
              <OrderBook symbol={SYMBOL} />
              <OrderForm symbol={SYMBOL} userId={user?.id ?? ''} />
            </div>
            <div>
              <TradeFeed />
            </div>
          </div>
        )}

        {tab === 'chain' && <ChainExplorer />}
      </main>
    </div>
  )
}
