import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  site: 'https://joyearnaud.github.io',
  base: '/automations',
  integrations: [
    starlight({
      title: 'automation',
      lastUpdated: false,
      social: [
        {
          icon: 'github',
          label: 'GitHub',
          href: 'https://github.com/joyearnaud/automations',
        },
      ],
    }),
  ],
});
