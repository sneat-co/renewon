/**
 * RenewOn's own capabilities — the language-independent spine. Names, leads and
 * every other word live in the copy layer (i18n/copy/*), keyed by `id`; this
 * file carries only what is the same in every language: emoji, honest status,
 * and the anchor slug.
 *
 * STATUS IS A TRUST DEVICE. Keep it truthful — a reader learns to believe the
 * rest of the page only because these pills don't flatter. As of 2026-07,
 * RenewOn tracks renewals you enter yourself (the dashboard is live and writes
 * to a backend that's deployed); the inbox scanning, the price/expiry watching
 * and the automatic save-into-your-Sneat-space are being built. Sell the whole
 * vision; label the wiring honestly.
 */
export type Status = 'live' | 'building' | 'planned';

export interface Feature {
  id: string;
  emoji: string;
  status: Status;
  /** URL anchor on the homepage (no per-feature pages in this MVP). */
  slug: string;
}

export const features: Feature[] = [
  { id: 'dashboard', emoji: '🗓️', status: 'live', slug: 'dashboard' },
  { id: 'discovery', emoji: '📥', status: 'planned', slug: 'discovery' },
  { id: 'monitoring', emoji: '🔔', status: 'planned', slug: 'monitoring' },
  { id: 'routing', emoji: '🔗', status: 'building', slug: 'routing' },
];

export const byId = (id: string): Feature | undefined =>
  features.find((f) => f.id === id);

export const liveFeatures = features.filter((f) => f.status === 'live');
export const comingFeatures = features.filter((f) => f.status !== 'live');

/** English fallback labels for the StatusPill when no copy is passed. */
export const STATUS_LABEL: Record<Status, string> = {
  live: 'Live now',
  building: 'Building',
  planned: 'Planned',
};
