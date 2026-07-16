/**
 * Single source of truth for the locales this landing supports.
 *
 * Consumed by LangSwitcher (the header dropdown), BaseLayout (html lang,
 * og:locale, hreflang alternates) and every page that builds a cross-locale
 * URL. Add a locale here once and those surfaces follow.
 *
 * ⚠️ Adding a locale here is NOT enough to make it reachable. `worker.js` keeps
 * its own RESERVED_LOCALES list, and any locale missing from it falls through
 * the edge router to the root-mounted Angular SPA — so a brand-new `/xx/` would
 * answer 200 with the app shell rather than 404, which is why this failure
 * hides so well. The two lists must be kept in sync BY HAND: worker.js is
 * deliberately dependency-free and cannot import this file.
 *
 * Why native-language labels, not flag emoji (ported from sneat.app):
 *  1. Flags mark countries, not languages. Russian is spoken far beyond Russia;
 *     no flag is neutral, and none of US/UK/CA/AU is neutral for English either.
 *  2. Windows does not render flag emoji — those visitors see bare
 *     regional-indicator letters in a box. Not fixable from CSS.
 *  3. Screen readers announce flag emoji unpredictably. A language name reads
 *     cleanly.
 * Native labels ("Русский") do the whole job with none of that.
 *
 * Font note: RenewOn's display face (Bitter) and body face (Mulish) both ship
 * Cyrillic, so — unlike sneat.app, which needs a secondary Lora face — there is
 * no per-script font gating to do here. Both scripts render in the brand faces.
 */

export type LangCode = 'en' | 'ru';

export interface Lang {
  code: LangCode;
  /** The language's name in its own language. Never a flag, never a code. */
  label: string;
  /**
   * 2-letter badge for the switcher on narrow screens, where the native label
   * doesn't fit. Latin letters on purpose (a non-Russian speaker hunting for
   * this control couldn't read «РУ»). Written per-locale, not derived from
   * `code`, because the derivation is wrong exactly where it matters
   * ('pt-br' → "PT", 'zh-cn' → "ZH").
   */
  short: string;
  /** BCP 47 tag, for lang=/hreflang= attributes. */
  tag: string;
  /** og:locale wants the underscored territory form. */
  ogLocale: string;
}

/** English is the default and owns the bare root. Default first, then by code. */
export const DEFAULT_LOCALE: LangCode = 'en';

export const langs: Lang[] = [
  { code: 'en', label: 'English', short: 'EN', tag: 'en', ogLocale: 'en_GB' },
  { code: 'ru', label: 'Русский', short: 'RU', tag: 'ru', ogLocale: 'ru_RU' },
];

export const langByCode = (code: LangCode): Lang =>
  langs.find((l) => l.code === code)!;

/** Matches a leading locale segment, and only a whole segment. */
const LOCALE_PREFIX = new RegExp(
  `^/(${langs.map((l) => l.code).join('|')})(?=/|$)`,
);

/**
 * Detect the locale from a pathname: "/ru/privacy/" → "ru", "/" → "en".
 *
 * Only an exact locale segment counts. `/my` is the app's dashboard and is also
 * two letters, so "any short first segment = locale" would swallow app routes.
 * Same reasoning as worker.js's explicit RESERVED_LOCALES list.
 */
export function localeFromPath(path: string): LangCode {
  return (path.match(LOCALE_PREFIX)?.[1] as LangCode) ?? DEFAULT_LOCALE;
}

/**
 * Strip the locale prefix to get the locale-independent route.
 * "/en/privacy/" → "/privacy/", "/ru/" → "/", "/" → "/".
 */
export function routeFromPath(path: string): string {
  return path.replace(LOCALE_PREFIX, '') || '/';
}

/**
 * Build the URL for a route in a given locale.
 *
 * The one asymmetry: the English *home* is the bare root `/`, not `/en/` — the
 * canonical front door, and `/en/` 301s to it (worker.js). Every other page,
 * English included, carries its locale prefix (`/en/privacy/`, `/ru/privacy/`).
 * That prefix is load-bearing: this landing shares one origin with the
 * root-mounted app, and the `/{locale}/*` subtree is what separates landing
 * space from application space.
 */
export function localeHref(code: LangCode, route: string = '/'): string {
  const r = route.startsWith('/') ? route : `/${route}`;
  if (code === DEFAULT_LOCALE && r === '/') return '/';
  return `/${code}${r === '/' ? '/' : r}`;
}
