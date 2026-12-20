import { defineCollection } from 'astro:content';
import { docsLoader, i18nLoader } from '@astrojs/starlight/loaders';
import { docsSchema, i18nSchema } from '@astrojs/starlight/schema';
import { z } from 'astro/zod';

export const collections = {
  docs: defineCollection({
    loader: docsLoader(),
    schema: docsSchema(),
  }),
  i18n: defineCollection({
    loader: i18nLoader(),
    schema: i18nSchema({
      extend: z.object({
        'footer.docs': z.string(),
        'footer.changelog': z.string(),
        'footer.github': z.string(),
        'footer.builtFor': z.string(),
        'footer.nav': z.string(),
      }),
    }),
  }),
};
