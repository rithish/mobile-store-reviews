import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  plugins: [react()],
  base: '/',
  build: {
    outDir: '../internal/api/static',
    // Deliberately false: `make web` removes generated artefacts itself so
    // that internal/api/static/.gitkeep always survives. That keepfile is what
    // keeps //go:embed static/* compiling on a fresh clone.
    emptyOutDir: false,
  },
  server: {
    proxy: {
      '/api': { target: 'http://127.0.0.1:9000', changeOrigin: true },
    },
  },
});
