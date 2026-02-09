type Props = {
  address: string
  onAddressChange: (v: string) => void
  onConnect: () => void
  loading: boolean
  error: string | null
}

export default function ConnectWallet({ address, onAddressChange, onConnect, loading, error }: Props) {
  return (
    <div className="space-y-4">
      <div>
        <label className="mb-1 block text-sm text-gray-400">Wallet address</label>
        <input
          type="text"
          value={address}
          onChange={(e) => onAddressChange(e.target.value)}
          placeholder="0x... or leave empty for mock"
          className="w-full rounded-lg border border-surface-border bg-surface px-3 py-2 text-white placeholder-gray-500 focus:border-accent-blue focus:outline-none"
        />
      </div>
      {error && <p className="text-sm text-accent-red">{error}</p>}
      <button
        type="button"
        onClick={onConnect}
        disabled={loading}
        className="w-full rounded-lg bg-accent-blue py-2.5 font-medium text-white transition hover:opacity-90 disabled:opacity-50"
      >
        {loading ? 'Connecting…' : 'Connect Wallet'}
      </button>
      <p className="text-xs text-gray-500">Mock: no real wallet required. Use any address or generate one.</p>
    </div>
  )
}
