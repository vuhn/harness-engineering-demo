import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  // The files bucket allows CORS from this origin (docs/ARCHITECTURE.md).
  // /v1 goes to the gateway, so the browser needs no CORS.
  server: { port: 3001, strictPort: true, proxy: { '/v1': 'http://127.0.0.1:8080' } },
  preview: { port: 3001, strictPort: true, proxy: { '/v1': 'http://127.0.0.1:8080' } },
  test: { environment: 'jsdom', setupFiles: './src/test-setup.ts' },
})
