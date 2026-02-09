import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useDispatch, useSelector } from 'react-redux'
import type { RootState } from '../store'
import { setCredentials, setError, setLoading } from '../store/authSlice'
import { signIn } from '../api/client'
import ConnectWallet from '../components/ConnectWallet'

export default function Login() {
  const navigate = useNavigate()
  const dispatch = useDispatch()
  const [address, setAddress] = useState('')
  const loading = useSelector((s: RootState) => s.auth.loading)
  const error = useSelector((s: RootState) => s.auth.error)

  const handleConnect = async () => {
    const addr = address.trim() || `0x${Math.random().toString(16).slice(2, 42)}`
    dispatch(setLoading(true))
    dispatch(setError(null))
    try {
      const { jwt, user } = await signIn(addr, 'mock-signature', 'Sign in to Stock Brokerage', 'nonce')
      dispatch(setCredentials({ jwt, user }))
      navigate('/')
    } catch (e: unknown) {
      dispatch(setError(e instanceof Error ? e.message : 'Sign-in failed'))
    } finally {
      dispatch(setLoading(false))
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center p-4">
      <div className="w-full max-w-md rounded-xl bg-surface-card border border-surface-border p-8 shadow-xl">
        <h1 className="mb-2 text-2xl font-semibold text-white">Stock Brokerage</h1>
        <p className="mb-6 text-gray-400">Sign in with your wallet (EIP-4361 mock)</p>
        <ConnectWallet
          address={address}
          onAddressChange={setAddress}
          onConnect={handleConnect}
          loading={loading}
          error={error}
        />
      </div>
    </div>
  )
}
