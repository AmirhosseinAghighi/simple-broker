import { configureStore } from '@reduxjs/toolkit'
import authReducer from './authSlice'
import tradesReducer from './tradesSlice'

export const store = configureStore({
  reducer: {
    auth: authReducer,
    trades: tradesReducer,
  },
})

export type RootState = ReturnType<typeof store.getState>
export type AppDispatch = typeof store.dispatch
