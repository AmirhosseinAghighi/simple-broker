import { useState, useEffect } from 'react'
import { getPortfolio, type PortfolioPosition } from '../api/client'

type Props = { userId: string }

export default function PortfolioView({ userId }: Props) {
  const [positions, setPositions] = useState<PortfolioPosition[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!userId) {
      setPositions([])
      setLoading(false)
      return
    }
    let cancelled = false
    setLoading(true)
    getPortfolio(userId)
      .then((d) => {
        if (!cancelled) {
          setPositions(d.positions ?? [])
          setError(null)
        }
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : 'Failed to load portfolio')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => { cancelled = true }
  }, [userId])

  return (
    <div className="rounded-xl border border-surface-border bg-surface-card p-4">
      <h2 className="mb-3 text-lg font-medium text-white">Portfolio (سبد سهام)</h2>
      <p className="mb-3 text-sm text-gray-400">Holdings from settled trades (blockchain ledger).</p>
      {error && <p className="text-sm text-accent-red">{error}</p>}
      {loading && <p className="text-gray-400">Loading...</p>}
      {!loading && positions.length === 0 && !error && (
        <p className="text-gray-500">No positions yet. Place buy orders and wait for matches to see holdings here.</p>
      )}
      <div className="space-y-2">
        {positions.map((p) => (
          <div key={p.symbol} className="flex justify-between rounded border border-surface-border bg-surface px-3 py-2">
            <span className="font-medium text-white">{p.symbol}</span>
            <span className="text-accent-green">{p.quantity.toFixed(2)}</span>
          </div>
        ))}
      </div>
    </div>
  )
}
