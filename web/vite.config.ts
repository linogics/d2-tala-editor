import { defineConfig } from 'vitest/config'
import { svelte } from '@sveltejs/vite-plugin-svelte'

export default defineConfig({
  base: './',
  plugins: [svelte()],
  // CI sets VERSION to the release tag.
  define: { __VERSION__: JSON.stringify(process.env.VERSION || 'dev') },
  // The UI flows run dozens of engine calls each, the default 5 s is too close on a busy machine.
  test: { testTimeout: 20_000 },
  // Svelte must resolve its browser build for mount() in jsdom tests.
  ...(process.env.VITEST ? { resolve: { conditions: ['browser'] } } : {}),
})
