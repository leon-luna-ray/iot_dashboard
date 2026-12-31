import { cloudflare } from '@cloudflare/vite-plugin';
import { defineConfig } from 'vite';

// The page is built into public/ first, see package.json
export default defineConfig({ plugins: [cloudflare()] });
