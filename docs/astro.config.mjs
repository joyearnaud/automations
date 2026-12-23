import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  site: 'https://joyearnaud.github.io',
  base: '/automations',
  integrations: [
    starlight({
      title: 'automation',
      defaultLocale: 'root',
      locales: {
        root: { label: 'English', lang: 'en' },
        fr: { label: 'Français', lang: 'fr' },
      },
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
          translations: { fr: 'Prise en main' },
          items: [{ autogenerate: { directory: 'get-started' } }],
        },
        {
          label: 'Concepts',
          translations: { fr: 'Concepts' },
          items: [{ autogenerate: { directory: 'concepts' } }],
        },
        {
          label: 'Guides',
          translations: { fr: 'Guides' },
          items: [{ autogenerate: { directory: 'guides' } }],
        },
        {
          label: 'Reference',
          translations: { fr: 'Référence' },
          items: [{ autogenerate: { directory: 'reference' } }],
        },
        {
          label: 'Decisions',
          translations: { fr: 'Décisions' },
          items: [{ autogenerate: { directory: 'decisions' } }],
        },
        { label: 'Changelog', translations: { fr: 'Journal des modifications' }, slug: 'changelog' },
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
