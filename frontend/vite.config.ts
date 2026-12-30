import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// El backend Go sirve el contenido de dist/ embebido en el binario. En
// desarrollo, Vite hace de proxy de /api hacia el servidor local.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
  build: {
    outDir: 'dist',
    sourcemap: false,
    chunkSizeWarningLimit: 1200,
  },
});
