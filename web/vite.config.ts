import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
  build: {
    // Naive UI is the bulk of the bundle; keep the warning threshold honest
    // but above the expected single-chunk size.
    chunkSizeWarningLimit: 1200,
  },
})
