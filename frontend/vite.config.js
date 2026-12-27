import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  // Font dan gambar tetap menjadi file agar sesuai Content-Security-Policy backend.
  build: { assetsInlineLimit: 0 },
  // Lewat proxy, browser melihat API di origin yang sama sehingga tidak perlu CORS.
  server: { proxy: { '/api': { target: 'http://127.0.0.1:8080', changeOrigin: false } } },
})
