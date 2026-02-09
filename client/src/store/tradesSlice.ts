import { createSlice } from '@reduxjs/toolkit'

export type TradeEvent = {
  type: 'trade'
  data: {
    trade_id: string
    symbol: string
    buyer_user_id: string
    seller_user_id: string
    quantity: number
    price: number
    timestamp?: number
  }
}

type TradesState = {
  recent: TradeEvent['data'][]
  maxRecent: number
}

const initialState: TradesState = {
  recent: [],
  maxRecent: 50,
}

const tradesSlice = createSlice({
  name: 'trades',
  initialState,
  reducers: {
    addTrade: (state, action: { payload: TradeEvent['data'] }) => {
      state.recent.unshift(action.payload)
      if (state.recent.length > state.maxRecent) {
        state.recent = state.recent.slice(0, state.maxRecent)
      }
    },
  },
})

export const { addTrade } = tradesSlice.actions
export default tradesSlice.reducer
