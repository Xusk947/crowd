import { defineRouting } from 'next-intl/routing';

export const LOCALES = ['en', 'ru']

export const routing = defineRouting({
    // A list of all locales that are supported
    locales: LOCALES,

    // Used when no locale matches
    defaultLocale: 'en',
    localeDetection: true,
    localePrefix: 'always'
});