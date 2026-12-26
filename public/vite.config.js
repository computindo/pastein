import { defineConfig } from 'vite';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  plugins: [tailwindcss()],
  base: '/',
  publicDir: false,
  build: {
    outDir: '.',
    emptyOutDir: false,
    assetsDir: 'assets',
    manifest: true,
    rollupOptions: {
      input: {
        main: 'ts/main.ts',
        view: 'ts/view.ts',
        recent: 'ts/recent.ts',
        pwa: 'ts/pwa.ts',
        style: 'css/main.css',
      },
    },
  },
});
