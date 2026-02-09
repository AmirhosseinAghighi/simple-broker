import { useEffect, useRef } from 'react'

const WS_URL = (() => {
  const base = typeof window !== 'undefined' && window.location.origin
  if (base?.startsWith('http:')) return base.replace('http:', 'ws:') + '/ws'
  if (base?.startsWith('https:')) return base.replace('https:', 'wss:') + '/ws'
  return 'ws://localhost:8080/ws'
})()

export function useWebSocket(onMessage: (data: string) => void) {
  const onMessageRef = useRef(onMessage)
  onMessageRef.current = onMessage

  useEffect(() => {
    let ws: WebSocket | null = null
    let closed = false

    const connect = () => {
      if (closed) return
      ws = new WebSocket(WS_URL)
      ws.onmessage = (e) => {
        if (typeof e.data === 'string') onMessageRef.current(e.data)
      }
      ws.onclose = () => {
        if (!closed) setTimeout(connect, 3000)
      }
      ws.onerror = () => {}
    }
    connect()
    return () => {
      closed = true
      ws?.close()
    }
  }, [])
}
