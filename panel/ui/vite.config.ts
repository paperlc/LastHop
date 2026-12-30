import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// The panel is embedded into the Go binary and served from 127.0.0.1 with a
// strict CSP, so the bundle must stay free of inline scripts and remote URLs.
export default defineConfig({
  plugins: [vue()],
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    modulePreload: false,
  },
})
