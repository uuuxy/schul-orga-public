import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vitest/config';

// Alles zu Bau, Entwicklung und Tests steht hier; eine svelte.config.js liest SvelteKit nicht mehr.
export default defineConfig({
    plugins: [
        tailwindcss(),
        sveltekit({
            compilerOptions: { runes: true },
            // Fertige Dateien, die das Backend ausliefert: Jede Adresse beginnt mit index.html.
            adapter: adapter({ pages: 'dist', assets: 'dist', fallback: 'index.html' }),
            // Nur eigene Skripte. Die Prüfsummen schreibt der Bau in die Seite (backend/cmd/server/oberflaeche.go).
            csp: { mode: 'hash', directives: { 'script-src': ['self'] } }
        })
    ],
    server: {
        port: 5173,
        strictPort: true,
        hmr: { protocol: 'ws', host: 'localhost', port: 5173 },
        proxy: {
            '/api': {
                target: 'http://localhost:8080',
                changeOrigin: true,
                ws: true // die Live-Verbindung (/api/events)
            }
        }
    },
    build: { target: 'esnext' },

    test: {
        environment: 'jsdom',
        include: ['src/**/*.test.ts'],
        setupFiles: ['src/test/setup.ts'],
        globals: true,
        coverage: {
            provider: 'v8',
            reporter: ['text', 'html', 'lcov'],
            include: ['src/lib/**/*.{ts,svelte}'],
            exclude: ['src/lib/**/*.test.ts', 'src/lib/models/**', 'src/lib/types/**']
        }
    },
    // Vitest läuft in Node, geprüft wird aber, was der Browser bekommt.
    resolve: process.env.VITEST ? { conditions: ['browser'] } : undefined
});
