import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// The browser build: plain Svelte, no custom renderer.
export default defineConfig({ plugins: [svelte()], build: { outDir: 'dist/web' } });
