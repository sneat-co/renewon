/**
 * Canonical site constants for renewon.app.
 *
 * Design approach ported from sneat.app — see backstage
 * marketing/sneat-app-website-vision.md. The invariants: sell relief,
 * recognition and trust (never a feature grid), a warm-hearth register, honest
 * status pills, and never invented proof. RenewOn owns a warm TEAL + AMBER
 * palette so it collides with no sibling (sneat.app = terracotta, togethered =
 * pine, Assetus = indigo) — see styles/tokens.css.
 *
 * English source of truth for the words a reader sees; the per-locale copy
 * layer (src/i18n/copy/*) derives from these so it cannot drift.
 */
export const SITE = {
  name: 'RenewOn',
  brand: 'RenewOn',
  domain: 'renewon.app',
  url: 'https://renewon.app',

  /** Hero. Relief and recognition — not capability. */
  headline: 'Nothing important expires while you weren’t looking.',

  /** The line under the wordmark. */
  tagline: 'All your renewals, in one place — on time.',

  description:
    'RenewOn keeps the renewals, expiries and quiet auto-charges of a whole life in one place you actually check — so the passport, the policy and the free trial that quietly became a subscription stop being your problem to remember.',

  /** The app lives at the root; /login is a real, live route. */
  appUrl: '/login',

  /**
   * Header CTA. "Open" rather than "Sign in": this landing owns `/` for
   * everyone, and a large share of visitors already have a session — telling
   * them to sign in is telling them to do something they've done.
   */
  navCta: 'Open the app',
  cta: 'Start free',
  /** A promise carried beside every primary CTA — don't soften it. */
  ctaNote: 'Free to start. Your data stays yours.',
  ctaSecondary: 'See how it fits',

  companyUrl: 'https://sneat.co/',
  /** The ecosystem — the other products, not the company page. */
  productsUrl: 'https://sneat.co/products/',
  /** GA4 id for renewon.app — property 554086033 in the Sneat account. */
  gaId: 'G-9N7Q66KHK4' as string,
} as const;
