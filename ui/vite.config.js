import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// The build is embedded into the Go binary (internal/app/web.go).
export default defineConfig({
  plugins: [react()],
  build: { outDir: '../internal/app/web', emptyOutDir: true, assetsInlineLimit: 0 },
  // `npm run dev` serves the UI from the Mac against a running backend.
  server: { proxy: { '/api': { target: process.env.VIEWPORT_URL || 'http://10.0.0.2', changeOrigin: true, headers: { origin: '' } } } },
});
