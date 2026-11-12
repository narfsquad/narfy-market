/// <reference types="vitest/config" />
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'

const backend = process.env.VITE_BACKEND_URL ?? 'http://localhost:8080'

export default defineConfig({
    plugins: [react(), tailwindcss()],
    resolve: {
        alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
    },
    server: {
        port: 5173,
        // Same-origin proxy so the session cookie just works in development.
        proxy: { '/api': { target: backend, changeOrigin: false } },
    },
    build: {
        // three.js is lazy loaded on the landing page only, a big chunk is fine.
        chunkSizeWarningLimit: 1000,
        rollupOptions: {
            output: {
                manualChunks(id) {
                    if (/node_modules\/(three|@react-three)/.test(id)) return 'three'
                    if (/node_modules\/(recharts|d3-)/.test(id)) return 'charts'
                    return undefined
                },
            },
        },
    },
    test: {
        globals: true,
        environment: 'jsdom',
        setupFiles: ['./src/test/setup.ts'],
        css: false,
    },
})
