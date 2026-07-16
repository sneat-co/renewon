/**
 * The contract every locale must satisfy to render the site.
 *
 * One template, N copy modules. Nothing a reader sees is typed into a page or
 * component — if you're adding a user-facing string in markup, it belongs here,
 * or the next locale silently ships English. The type-checker tells you exactly
 * which strings a new locale still owes, which is the whole reason this is an
 * explicit interface rather than a loose Record<string, string>.
 *
 * Emoji, status and slugs live in ../../data/* (the same in every language);
 * this layer carries only words.
 */
import type { Status } from '../../data/features';

/** An everyday scene. Never a feature. */
export interface SceneCopy {
  emoji: string;
  title: string;
  /** The situation, as it actually happens. */
  scene: string;
  /** Life today. */
  without: string;
  /** Life with it — quieter, not louder. */
  with: string;
  /** Alt for the scene photo — written from the actual image, never the brief. */
  alt: string;
}

/** One of RenewOn's own capabilities — name + one-line promise. Keyed by id. */
export interface FeatureCopy {
  name: string;
  lead: string;
}

export interface Copy {
  /** Hero + shared CTA furniture (English source: config.ts). */
  site: {
    headline: string;
    tagline: string;
    description: string;
    /** Header button. */
    navCta: string;
    /** Header button, narrow screens (≤430px). Keep the verb, drop the object. */
    navCtaShort: string;
    /** Primary in-page CTA. */
    cta: string;
    ctaSecondary: string;
    /** A promise, not decoration — don't soften "free". */
    ctaNote: string;
    heroMicro: string;
  };

  nav: { label: string; href: string }[];

  /** Trust device. Must always tell the truth. */
  statusLabel: Record<Status, string>;

  /** RenewOn's own capabilities, keyed by data/features id. */
  features: Record<string, FeatureCopy>;

  chaos: { eyebrow: string; title: string; paras: string[] };

  day: {
    eyebrow: string;
    title: string;
    lead: string;
    /** Keyed by feature id, matching data/day.ts beats. */
    beats: Record<string, { what: string }>;
    /** "that was …" — the credit line before the capability name. */
    creditPrefix: string;
    closing: string;
    /** The qualification, AFTER the payoff — see day.honest in the homepage. */
    honest: string;
    honestLink: string;
  };

  scenes: {
    eyebrow: string;
    title: string;
    lead: string;
    todayLabel: string;
    withLabel: string;
    items: SceneCopy[];
  };

  connections: {
    eyebrow: string;
    title: string;
    lead: string;
    /** Why RenewOn is better beside each module, keyed by data/connections id. */
    because: Record<string, string>;
    /** Load-bearing: most of this wiring is designed, not shipped. */
    note: string;
  };

  status: {
    eyebrow: string;
    title: string;
    leadHtml: string;
    liveHeading: string;
    comingHeading: string;
    foot: string;
  };

  privacy: {
    eyebrow: string;
    title: string;
    leadHtml: string;
    usual: { heading: string; line: string; body: string };
    ours: { heading: string; line: string; body: string };
    incentiveHtml: string;
    tiles: { heading: string; body: string }[];
    cta: string;
  };

  payoff: {
    eyebrow: string;
    title: string;
    lead: string;
    /** `strike` is the thing that stops happening; `rest` completes the line. */
    items: { emoji: string; strike: string; rest: string }[];
  };

  ctaBand: { heading: string; text: string };

  footer: {
    main: { title: string; links: { label: string; href: string }[] };
    /** Column of RenewOn capabilities; generated from data + `features`. */
    piecesTitle: string;
    about: { title: string; links: { label: string; href: string }[] };
    copyright: string;
    /** Split so "Sneat ecosystem" can be a link without HTML in the copy. */
    ecosystem: { before: string; link: string; after: string };
  };

  /** Shared breadcrumb root — the wordmark, linking home. */
  breadcrumbHome: string;

  /** /{locale}/privacy/ — the deal, not a disclosure. */
  privacyPage: {
    seoTitle: string;
    seoDescription: string;
    breadcrumb: string;
    title: string;
    lede: string;
    short: { eyebrow: string; title: string; lead: string };
    promises: { emoji: string; title: string; text: string }[];
    exchange: {
      eyebrow: string;
      title: string;
      lead: string;
      giveHeading: string;
      give: string[];
      getHeading: string;
      get: string[];
      neverLabel: string;
      never: string;
    };
    answers: { eyebrow: string; title: string; lead: string };
    questions: { q: string; a: string }[];
    fineprint: string;
  };

  /** The reserved-path 404. */
  notFound: {
    seoTitle: string;
    seoDescription: string;
    eyebrow: string;
    title: string;
    body: string;
    backHome: string;
  };

  /** Alt text for the photos the homepage owns (hero + the chaos pile). */
  photos: { hero: string; chaos: string };

  /** Language switcher a11y label. */
  langLabel: string;

  /** Strings only assistive tech reads — they translate too. */
  a11y: {
    skipToContent: string;
    primaryNav: string;
    brandHome: string;
  };
}
