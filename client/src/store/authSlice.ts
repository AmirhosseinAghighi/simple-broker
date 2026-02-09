import { createSlice } from '@reduxjs/toolkit'

export type User = {
  id: string
  wallet_address: string
  email?: string
  created_at: string
}

type AuthState = {
  jwt: string | null
  user: User | null
  loading: boolean
  error: string | null
}

const initialState: AuthState = {
  jwt: localStorage.getItem('jwt'),
  user: (() => {
    try {
      const u = localStorage.getItem('user')
      return u ? JSON.parse(u) : null
    } catch {
      return null
    }
  })(),
  loading: false,
  error: null,
}

const authSlice = createSlice({
  name: 'auth',
  initialState,
  reducers: {
    setCredentials: (state, action: { payload: { jwt: string; user: User } }) => {
      state.jwt = action.payload.jwt
      state.user = action.payload.user
      state.error = null
      localStorage.setItem('jwt', action.payload.jwt)
      localStorage.setItem('user', JSON.stringify(action.payload.user))
    },
    setLoading: (state, action: { payload: boolean }) => {
      state.loading = action.payload
    },
    setError: (state, action: { payload: string | null }) => {
      state.error = action.payload
    },
    logout: (state) => {
      state.jwt = null
      state.user = null
      localStorage.removeItem('jwt')
      localStorage.removeItem('user')
    },
  },
})

export const { setCredentials, setLoading, setError, logout } = authSlice.actions
export default authSlice.reducer
