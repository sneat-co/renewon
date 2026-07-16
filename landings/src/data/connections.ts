/**
 * How RenewOn fits the rest of a Sneat space. Each entry is a module RenewOn
 * quietly hands work to (or takes it from) — the `because` line, in human
 * words, lives in the copy layer keyed by `id`. A connection is a moment where
 * one thing did another's job, never a dependency arrow.
 *
 * `name` is the app's menu/product name and is DELIBERATELY not in the copy
 * layer: it must NOT be translated. The app itself isn't localised yet, so a
 * Russian visitor still sees "Sneat Contacts" in the menu — promising
 * «Контакты Sneat» here would send them hunting for a label that doesn't exist.
 *
 * `status` reflects the connected module's own reality: Contacts/Calendar/
 * Assets are live ecosystem-wide; the automatic save FROM RenewOn into them is
 * the part being built (see the connections note in the copy layer).
 */
import type { Status } from './features';

export interface Connection {
  id: string;
  emoji: string;
  /** The app's menu name — never translated. */
  name: string;
  status: Status;
}

export const connections: Connection[] = [
  { id: 'contacts', emoji: '👤', name: 'Sneat Contacts', status: 'live' },
  { id: 'calendar', emoji: '🗓️', name: 'Sneat Calendar', status: 'live' },
  { id: 'assets', emoji: '📦', name: 'Sneat Assets', status: 'live' },
  { id: 'documents', emoji: '📄', name: 'Sneat Documents', status: 'building' },
  { id: 'requoter', emoji: '💬', name: 'ReQuoter', status: 'planned' },
];
