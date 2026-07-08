import { defineConfig } from 'astro/config';
import sitemap from '@astrojs/sitemap';

// Served from the custom domain poseidonix.io at the site root.
export default defineConfig({
  site: 'https://poseidonix.io',
  build: { assets: 'static' },
  integrations: [sitemap()],
});
