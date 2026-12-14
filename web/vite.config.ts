import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

// The Go server owns /api and /healthz; the Vite dev server proxies to it so
// the frontend runs with hot reload while the API stays in Go.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': { target: 'http://127.0.0.1:8080' },
      '/healthz': { target: 'http://127.0.0.1:8080' },
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
  },
  test: {
    environment: 'node',
    include: ['src/**/*.test.ts'],
  },
})
