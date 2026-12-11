import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  site: 'https://joyearnaud.github.io',
  base: '/automations',
  integrations: [
    starlight({
      title: 'automation',
      lastUpdated: false,
      customCss: [
        '@fontsource-variable/fraunces',
        '@fontsource-variable/karla',
        '@fontsource-variable/jetbrains-mono',
        './src/styles/theme.css',
        './src/styles/landing.css',
      ],
      components: {
        Footer: './src/components/Footer.astro',
      },
      sidebar: [
        {
          label: 'Get started',
          items: [{ autogenerate: { directory: 'get-started' } }],
        },
        {
          label: 'Concepts',
          items: [{ autogenerate: { directory: 'concepts' } }],
        },
        {
          label: 'Guides',
          items: [{ autogenerate: { directory: 'guides' } }],
        },
        {
          label: 'Reference',
          items: [{ autogenerate: { directory: 'reference' } }],
        },
        {
          label: 'Decisions',
          items: [{ autogenerate: { directory: 'decisions' } }],
        },
        { label: 'Changelog', slug: 'changelog' },
      ],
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
