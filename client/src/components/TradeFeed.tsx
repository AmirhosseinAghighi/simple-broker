import { useSelector } from 'react-redux'
import type { RootState } from '../store'

export default function TradeFeed() {
  const recent = useSelector((s: RootState) => s.trades.recent)

  return (
    <div className="rounded-xl border border-surface-border bg-surface-card p-4">
      <h2 className="mb-3 text-lg font-medium text-white">Recent trades</h2>
      <div className="max-h-64 space-y-1 overflow-y-auto text-sm">
        {recent.length === 0 && <p className="text-gray-500">No trades yet. Place orders to see fills here and via WebSocket.</p>}
        {recent.map((t, i) => (
          <div key={t.trade_id ?? i} className="flex justify-between">
            <span className={t.price ? 'text-accent-green' : 'text-gray-400'}>
              {t.symbol} {t.quantity} @ {t.price?.toFixed(2)}
            </span>
          </div>
        ))}
      </div>
    </div>
  )
}
