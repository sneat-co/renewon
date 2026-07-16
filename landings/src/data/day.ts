/**
 * "One ordinary week" — the compounding argument told as time passing, not as a
 * diagram. Each beat is a thing that quietly happened, credited to the RenewOn
 * capability that (will have) handled it. The words — the `time` label and the
 * `what` line — live in the copy layer keyed by `credit`; this file fixes only
 * the order, the emoji, and which capability gets the credit.
 *
 * Renewals move on a weekly/monthly cadence, not an hourly one, so the beats
 * are days of a week rather than clock times — the honest analogue of
 * sneat.app's "an ordinary Tuesday".
 */
export interface DayBeat {
  emoji: string;
  /** Which feature (data/features id) quietly did this. */
  credit: string;
}

// Each beat credits a DISTINCT feature — the copy layer keys beats by `credit`,
// so two beats sharing one credit would render the same line twice.
export const day: DayBeat[] = [
  { emoji: '📩', credit: 'discovery' },
  { emoji: '💳', credit: 'monitoring' },
  { emoji: '🔗', credit: 'routing' },
  { emoji: '🗓️', credit: 'dashboard' },
];
