const BASE = ''

function getAuthHeaders(): HeadersInit {
  const jwt = localStorage.getItem('jwt')
  const h: HeadersInit = { 'Content-Type': 'application/json' }
  if (jwt) (h as Record<string, string>)['Authorization'] = `Bearer ${jwt}`
  return h
}

export async function signIn(address: string, signature?: string, message?: string, nonce?: string) {
  const res = await fetch(`${BASE}/auth/sign-in`, {
    method: 'POST',
    headers: getAuthHeaders(),
    body: JSON.stringify({ address, signature, message, nonce }),
  })
  if (!res.ok) {
    const t = await res.text()
    throw new Error(t || res.statusText)
  }
  return res.json()
}

export async function getMe() {
  const res = await fetch(`${BASE}/auth/me`, { headers: getAuthHeaders() })
  if (!res.ok) throw new Error(await res.text() || res.statusText)
  return res.json()
}

export async function submitOrder(userId: string, symbol: string, side: 'buy' | 'sell', type: 'limit' | 'market', quantity: number, price: number) {
  const res = await fetch(`${BASE}/order`, {
    method: 'POST',
    headers: getAuthHeaders(),
    body: JSON.stringify({
      user_id: userId,
      symbol,
      side,
      type,
      quantity,
      price: type === 'limit' ? price : 0,
    }),
  })
  if (!res.ok) throw new Error(await res.text() || res.statusText)
  return res.json()
}

export async function getOrderBook(symbol: string, depth = 20) {
  const res = await fetch(`${BASE}/orderbook?symbol=${encodeURIComponent(symbol)}&depth=${depth}`)
  if (!res.ok) throw new Error(await res.text() || res.statusText)
  return res.json()
}

export async function getChain(from = 0, limit = 50) {
  const res = await fetch(`${BASE}/chain?from=${from}&limit=${limit}`)
  if (!res.ok) throw new Error(await res.text() || res.statusText)
  return res.json()
}

export type StockItem = {
  symbol: string
  name: string
  currency: string
  last_price: number
  change_24h: number
  volume_24h: number
  updated_at: number
}

export async function getStocks(symbolFilter = ''): Promise<{ stocks: StockItem[]; total_count: number }> {
  const q = symbolFilter ? `?symbol_filter=${encodeURIComponent(symbolFilter)}` : ''
  const res = await fetch(`${BASE}/stocks${q}`)
  if (!res.ok) throw new Error(await res.text() || res.statusText)
  return res.json()
}

export async function getStock(symbol: string): Promise<{ stock: StockItem }> {
  const res = await fetch(`${BASE}/stock/${encodeURIComponent(symbol)}`)
  if (!res.ok) throw new Error(await res.text() || res.statusText)
  return res.json()
}

export type PortfolioPosition = { symbol: string; quantity: number }

export async function getPortfolio(userId: string): Promise<{ user_id: string; positions: PortfolioPosition[] }> {
  const res = await fetch(`${BASE}/portfolio?user_id=${encodeURIComponent(userId)}`, { headers: getAuthHeaders() })
  if (!res.ok) throw new Error(await res.text() || res.statusText)
  return res.json()
}
