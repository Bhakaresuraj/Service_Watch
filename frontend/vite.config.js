import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    // During development, every request that starts with /api is forwarded
    // to the Go backend. This way the browser never complains about CORS.
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
