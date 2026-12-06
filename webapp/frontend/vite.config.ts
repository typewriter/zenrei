import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// `npm run dev` proxies the API to the Go server (`go run .` in webapp/).
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: { '/v1': 'http://localhost:8080' },
  },
})
