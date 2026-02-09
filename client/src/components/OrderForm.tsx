import { useState } from 'react'
import { useDispatch } from 'react-redux'
import { submitOrder } from '../api/client'
import { addTrade } from '../store/tradesSlice'

type Props = { symbol: string; userId: string }

export default function OrderForm({ symbol, userId }: Props) {
  const dispatch = useDispatch()
  const [side, setSide] = useState<'buy' | 'sell'>('buy')
  const [orderType, setOrderType] = useState<'limit' | 'market'>('limit')
  const [quantity, setQuantity] = useState('')
  const [price, setPrice] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!userId) return
    const qty = parseFloat(quantity)
    const pr = parseFloat(price)
    if (isNaN(qty) || qty <= 0) {
      setError('Invalid quantity')
      return
    }
    if (orderType === 'limit' && (isNaN(pr) || pr <= 0)) {
      setError('Limit order requires price')
      return
    }
    setError(null)
    setLoading(true)
    try {
      const res = await submitOrder(userId, symbol, side, orderType, qty, orderType === 'limit' ? pr : 0)
      if (res.fills?.length) {
        res.fills.forEach((f: { Quantity?: number; Price?: number; TradeID?: string; Symbol?: string; BuyerUserID?: string; SellerUserID?: string }) => {
          dispatch(addTrade({
            trade_id: f.TradeID ?? '',
            symbol: f.Symbol ?? symbol,
            buyer_user_id: f.BuyerUserID ?? '',
            seller_user_id: f.SellerUserID ?? '',
            quantity: f.Quantity ?? 0,
            price: f.Price ?? 0,
            timestamp: Date.now() / 1000,
          }))
        })
      }
      setQuantity('')
      setPrice('')
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Order failed')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="rounded-xl border border-surface-border bg-surface-card p-4">
      <h2 className="mb-3 text-lg font-medium text-white">Place order</h2>
      <form onSubmit={handleSubmit} className="space-y-3">
        <div className="flex gap-2">
          <button
            type="button"
            onClick={() => setSide('buy')}
            className={`flex-1 rounded py-2 text-sm font-medium ${side === 'buy' ? 'bg-accent-green/20 text-accent-green' : 'bg-surface border border-surface-border text-gray-400'}`}
          >
            Buy
          </button>
          <button
            type="button"
            onClick={() => setSide('sell')}
            className={`flex-1 rounded py-2 text-sm font-medium ${side === 'sell' ? 'bg-accent-red/20 text-accent-red' : 'bg-surface border border-surface-border text-gray-400'}`}
          >
            Sell
          </button>
        </div>
        <div className="flex gap-2">
          <button type="button" onClick={() => setOrderType('limit')} className={`rounded px-3 py-1.5 text-sm ${orderType === 'limit' ? 'bg-surface-border text-white' : 'text-gray-400'}`}>Limit</button>
          <button type="button" onClick={() => setOrderType('market')} className={`rounded px-3 py-1.5 text-sm ${orderType === 'market' ? 'bg-surface-border text-white' : 'text-gray-400'}`}>Market</button>
        </div>
        <input
          type="number"
          step="any"
          min="0"
          placeholder="Quantity"
          value={quantity}
          onChange={(e) => setQuantity(e.target.value)}
          className="w-full rounded border border-surface-border bg-surface px-3 py-2 text-white"
        />
        {orderType === 'limit' && (
          <input
            type="number"
            step="any"
            min="0"
            placeholder="Price"
            value={price}
            onChange={(e) => setPrice(e.target.value)}
            className="w-full rounded border border-surface-border bg-surface px-3 py-2 text-white"
          />
        )}
        {error && <p className="text-sm text-accent-red">{error}</p>}
        <button type="submit" disabled={loading} className="w-full rounded-lg bg-accent-blue py-2 text-white disabled:opacity-50">
          {loading ? 'Submitting…' : `${side === 'buy' ? 'Buy' : 'Sell'} ${symbol}`}
        </button>
      </form>
    </div>
  )
}
