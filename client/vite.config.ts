import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/auth': { target: 'http://localhost:8080', changeOrigin: true },
      '/stocks': { target: 'http://localhost:8080', changeOrigin: true },
      '/stock': { target: 'http://localhost:8080', changeOrigin: true },
      '/portfolio': { target: 'http://localhost:8080', changeOrigin: true },
      '/order': { target: 'http://localhost:8080', changeOrigin: true },
      '/orderbook': { target: 'http://localhost:8080', changeOrigin: true },
      '/submit': { target: 'http://localhost:8080', changeOrigin: true },
      '/cancel': { target: 'http://localhost:8080', changeOrigin: true },
      '/chain': { target: 'http://localhost:8080', changeOrigin: true },
      '/verify': { target: 'http://localhost:8080', changeOrigin: true },
      '/ws': { target: 'ws://localhost:8080', ws: true },
    },
  },
})
