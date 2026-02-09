import { useState, useEffect } from 'react'
import { getChain } from '../api/client'

type Block = {
  block_id: string
  previous_hash: string
  timestamp: number
  trade_id: string
  symbol: string
  buyer_user_id: string
  seller_user_id: string
  quantity: number
  price: number
  payload_hash: string
}

export default function ChainExplorer() {
  const [blocks, setBlocks] = useState<Block[]>([])
  const [total, setTotal] = useState(0)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    getChain(0, 50)
      .then((data) => {
        if (!cancelled) {
          setBlocks(data.blocks ?? [])
          setTotal(data.total_blocks ?? 0)
          setError(null)
        }
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : 'Failed to load chain')
      })
    return () => { cancelled = true }
  }, [])

  return (
    <div className="rounded-xl border border-surface-border bg-surface-card p-4">
      <h2 className="mb-3 text-lg font-medium text-white">Blockchain explorer</h2>
      <p className="mb-3 text-sm text-gray-400">Ledger integrity: {total} block(s)</p>
      {error && <p className="text-sm text-accent-red">{error}</p>}
      <div className="max-h-[60vh] space-y-2 overflow-y-auto">
        {blocks.map((b) => (
          <div key={b.block_id} className="rounded border border-surface-border bg-surface p-3 text-sm">
            <div className="font-mono text-gray-400">Block {b.block_id.slice(0, 8)}…</div>
            <div>Trade: {b.symbol} {b.quantity} @ {b.price} — {b.buyer_user_id} ↔ {b.seller_user_id}</div>
            <div className="text-xs text-gray-500">Prev: {b.previous_hash.slice(0, 16)}…</div>
          </div>
        ))}
      </div>
    </div>
  )
}
