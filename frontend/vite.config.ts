import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    // Same relative /api paths in dev and in docker: no CORS, no hardcoded hosts.
    proxy: {
      '/api': 'http://localhost:3000',
    },
  },
})
