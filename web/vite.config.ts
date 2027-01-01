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
    // Views and detail-page tabs are lazy chunks now; the largest remaining
    // chunk is the shared Naive UI core, well under this threshold.
    chunkSizeWarningLimit: 700,
    // JS/CSS minification stays on Vite's defaults (rolldown/lightningcss
    // in Vite 8; esbuild is not a dependency of this project).
    // Inline only tiny assets; anything bigger stays a cacheable file.
    assetsInlineLimit: 4096,
  },
})
