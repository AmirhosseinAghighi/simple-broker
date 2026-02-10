import { useState, useEffect } from 'react'
import { getOrderBook } from '../api/client'

type Props = { symbol: string }

type Level = { Price: number; Qty: number; NumOrders: number }

export default function OrderBook({ symbol }: Props) {
  const [bids, setBids] = useState<Level[]>([])
  const [asks, setAsks] = useState<Level[]>([])
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    const fetch_ = async () => {
      try {
        const data = await getOrderBook(symbol)
        if (!cancelled) {
          setBids(data.bids ?? [])
          setAsks(data.asks ?? [])
          setError(null)
        }
      } catch (e: unknown) {
        if (!cancelled) setError(e instanceof Error ? e.message : 'Failed to load')
      }
    }
    fetch_()
    const t = setInterval(fetch_, 2000)
    return () => {
      cancelled = true
      clearInterval(t)
    }
  }, [symbol])

  return (
    <div className="rounded-xl border border-surface-border bg-surface-card p-4">
      <h2 className="mb-3 text-lg font-medium text-white">Order book — {symbol}</h2>
      {error && <p className="text-sm text-accent-red">{error}</p>}
      {bids.length === 0 && asks.length === 0 && !error && (
        <p className="py-4 text-center text-gray-500">No orders yet. Place a limit order to see the book.</p>
      )}
      <div className="grid grid-cols-2 gap-4 text-sm">
        <div>
          <div className="mb-1 flex justify-between text-gray-400">
            <span>Price</span>
            <span>Size</span>
          </div>
          {bids.slice(0, 10).map((b, i) => (
            <div key={i} className="flex justify-between text-accent-green">
              <span>{b.Price.toFixed(2)}</span>
              <span>{b.Qty.toFixed(2)}</span>
            </div>
          ))}
        </div>
        <div>
          <div className="mb-1 flex justify-between text-gray-400">
            <span>Price</span>
            <span>Size</span>
          </div>
          {asks.slice(0, 10).map((a, i) => (
            <div key={i} className="flex justify-between text-accent-red">
              <span>{a.Price.toFixed(2)}</span>
              <span>{a.Qty.toFixed(2)}</span>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
