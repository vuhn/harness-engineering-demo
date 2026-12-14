import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  // The files bucket allows CORS from this origin (docs/ARCHITECTURE.md).
  server: { port: 3000, strictPort: true },
  preview: { port: 3000, strictPort: true },
  test: { environment: 'jsdom', setupFiles: './src/test-setup.ts' },
})
