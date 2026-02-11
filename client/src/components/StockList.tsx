import { useState, useEffect } from 'react'
import { getStocks, type StockItem } from '../api/client'

type Props = {
  onSelectSymbol: (symbol: string) => void
  selectedSymbol: string
}

export default function StockList({ onSelectSymbol, selectedSymbol }: Props) {
  const [stocks, setStocks] = useState<StockItem[]>([])
  const [search, setSearch] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    getStocks(search)
      .then((d) => {
        if (!cancelled) {
          setStocks(d.stocks ?? [])
          setError(null)
        }
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : 'Failed to load')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => { cancelled = true }
  }, [search])

  return (
    <div className="rounded-xl border border-surface-border bg-surface-card p-4">
      <h2 className="mb-3 text-lg font-medium text-white">Market – Search & select stock</h2>
      <input
        type="text"
        placeholder="Search by symbol or name..."
        value={search}
        onChange={(e) => setSearch(e.target.value)}
        className="mb-3 w-full rounded-lg border border-surface-border bg-surface px-3 py-2 text-white placeholder-gray-500"
      />
      {error && <p className="text-sm text-accent-red">{error}</p>}
      {loading && <p className="text-gray-400">Loading...</p>}
      <div className="max-h-80 overflow-y-auto">
        {!loading && stocks.length === 0 && <p className="text-gray-500">No stocks found.</p>}
        {stocks.map((s) => (
          <button
            type="button"
            key={s.symbol}
            onClick={() => onSelectSymbol(s.symbol)}
            className={`mb-1 flex w-full items-center justify-between rounded-lg px-3 py-2 text-left transition ${
              selectedSymbol === s.symbol ? 'bg-accent-blue/20 text-white' : 'hover:bg-surface-border/50'
            }`}
          >
            <span className="font-medium">{s.symbol}</span>
            <span className="text-gray-400">{s.name}</span>
            <span className={s.change_24h >= 0 ? 'text-accent-green' : 'text-accent-red'}>
              ${s.last_price.toFixed(2)} ({s.change_24h >= 0 ? '+' : ''}{s.change_24h.toFixed(2)}%)
            </span>
          </button>
        ))}
      </div>
    </div>
  )
}
