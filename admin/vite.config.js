import tailwindcss from '@tailwindcss/vite';
import vue from '@vitejs/plugin-vue';
import { defineConfig } from 'vite';

export default defineConfig({
    base: '/admin/',
    plugins: [tailwindcss(), vue()],
    build: {
        outDir: '../admin-dist',
        emptyOutDir: true
    },
    server: {
        proxy: {
            '/api': 'http://localhost:8080'
        }
    }
});