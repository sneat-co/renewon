# RenewOn

> **All your renewals in one place.** Never let insurance, passports,
> subscriptions, domains, memberships or important documents expire unnoticed.

RenewOn ([renewon.app](https://renewon.app)) is a Sneat ecosystem product: a
**user-controlled renewal graph and workflow layer**. Its foundational feature is
**email discovery** — connect Gmail/Outlook, RenewOn scans for renewal notices,
invoices, subscriptions, failed payments, card-expiry warnings and price rises,
then shows you what it found so you choose what to save into your private graph.
Saved items flow into the Sneat modules (Contactius, Calendarius, Assetus,
Documentus, Formius), and RenewOn hands off to **ReQuoter** when it's time to
compare, switch or renegotiate at renewal.

Product idea & rationale: [`backstage/spec/ideas/renewon.md`](https://github.com/sneat-co/backstage/blob/main/spec/ideas/renewon.md).

This repo is the **`renewon` product / implementation / app repo** — an Nx
workspace with an Angular + Ionic app that mounts the extension on the standard
Sneat app shell (auth, spaces, UI), plus a static **Astro landing site**
(`landings/`) that owns the public apex `renewon.app`. It was scaffolded from
[`sneat-ext-template`](https://github.com/sneat-co/sneat-ext-template).

## Repo model

Sneat extensions use the repository naming convention from
[`sneat-specs/standards/repo-naming.md`](https://github.com/sneat-co/sneat-specs/blob/main/standards/repo-naming.md):

- `renewon` — this product / implementation / app repo.
- `ext-renewon` — a public extension-definition repo containing the stable
  cross-repo boundary (`typespec/`, `backend/`, `frontend/`), to be created if
  and when RenewOn has cross-repo consumers.

Repo names and package names differ on purpose: the published frontend contract
package is `@sneat/extension-renewon-contract`. This repo keeps a local
`libs/extensions/renewon/contract` library so the app compiles from day one; it
graduates to `ext-renewon/frontend` when a cross-repo boundary is needed.

## Stack

- **Nx** workspace (`@nx/angular` 22)
- **Angular 21** + **Ionic 8**
- **Firebase** auth via the shared Sneat platform packages (`@sneat/app`,
  `@sneat/auth-ui`, …)
- **Vitest** unit tests, **Playwright** e2e

## Layout

```
apps/
  renewon-app/        # the Ionic app (composition root)
  renewon-app-e2e/    # Playwright e2e
libs/extensions/renewon/
  contract/            # starter public surface; graduates to ext-<id>/frontend
  internal/            # @sneat/extension-renewon-internal   — service impls + provideRenewOnInternal()
  shared/              # @sneat/extension-renewon-shared     — pages/components
landings/              # static Astro marketing site (the public apex) — see docs/HOSTING.md
```

## Wiring extension services (DI)

Consumers depend only on **`contract`** tokens; the **`internal`** lib binds those
tokens to implementations. There are two places to bind, and the choice matters
for startup cost. Full rationale in the
[frontend-apps standard](https://github.com/sneat-co/sneat-libs/blob/main/docs/extension-standards/frontend-apps.md).

**1. Root register function — `provideRenewOnInternal()` (default).** One function
binds **every** always-on contract token; the app calls it once at bootstrap
(`apps/renewon-app/src/main.ts`). Single wiring call, single audit site, no
unbound-token crashes.

```ts
// libs/extensions/renewon/internal/src/lib/provide-renewon-internal.ts
export function provideRenewOnInternal(): Provider[] {
  return [ListService, { provide: RENEWON_SERVICE, useExisting: ListService }];
}
```

**2. Lazy, route-scoped providers (for heavy, route-only capabilities).** When a
capability is reached on **one route** and drags in a **heavy or cross-extension
dependency** (e.g. a sibling extension's service that is *not* `providedIn:'root'`),
do **not** bind it at root — a user who never opens that route would pay for it.
Ship a route bundle whose `providers` create a child injector, so those services
load **only when the route activates**. `internal` may import `shared`, so the
route can lazy-load the shared page while the page still injects only the token:

```ts
// libs/extensions/renewon/internal/src/lib/provide-renewon-<feature>.ts
export function provideRenewOn<Feature>(): Provider[] {
  return [
    HeavyDep,                                       // not providedIn:'root'
    <Feature>Service,
    { provide: <FEATURE>_SERVICE, useExisting: <Feature>Service },
  ];
}

export const template<Feature>Routes: Route[] = [
  {
    path: '<feature>/:id',
    providers: [...provideRenewOn<Feature>()],     // route-scoped, lazy
    loadComponent: () =>
      import('@sneat/extension-renewon-shared').then((m) => m.<Feature>PageComponent),
  },
];
```

The host mounts `...template<Feature>Routes` under its space shell; the same export
serves both `renewon-app` and the main Sneat app. Rule of thumb: **bind in
`provideRenewOnInternal()` by default; move a binding to a route-scoped bundle
when it is used on one route only *and* pulls in a heavy/cross-extension dep.**

## Outstanding placeholders

Scaffolding from the template cannot know per-property IDs, so these are still to
be set by hand before/at launch:

- **Google Analytics (landing)** — replace the `G-XXXXXXXXXX` placeholder in
  `GA_MEASUREMENT_ID` at the top of `landings/src/layouts/BaseLayout.astro` with
  renewon.app's GA4 Measurement ID. Look it up (or add a new property) in
  [`sneat-ops/data/ga-properties.json`](https://github.com/sneat-co/sneat-ops/blob/main/data/ga-properties.json),
  keyed by domain. **Until it's replaced, GA is inert** — the tag is not loaded
  and nothing is recorded. See [Analytics](#analytics-ga4) below.
- **Google Analytics (app)** — add `googleAnalytics: { measurementId: 'G-…' }`
  to `apps/renewon-app/src/environments/environment.ts` (use the **same** ID as
  the landing — the app reports to the same per-domain property, tagged
  `surface=app`).
- **Domain** — the `landings/` apex (`renewon.app`) is already set in
  `astro.config.mjs` and `wrangler.jsonc`; deploy steps are in
  [`DEPLOYMENT.md`](DEPLOYMENT.md) and [`docs/HOSTING.md`](docs/HOSTING.md).

## Develop

```sh
pnpm install
pnpm exec nx serve renewon-app          # dev server
pnpm exec nx build renewon-app          # production build -> dist/apps/renewon-app/browser
pnpm exec nx run-many -t lint test build
```

## Landing site (`landings/`)

A static **Astro** marketing site that owns the public apex domain. The Angular
app is mounted at the **root of the same origin**; a Cloudflare Worker
(`landings/worker.js`) routes reserved public paths (`/`, `/{locale}/*`, static
files) to the landing and everything else to the app. `pnpm build` produces the
combined distribution. The scaffold is apex-only by default with `example.com`
placeholders. See the routing model in [`docs/HOSTING.md`](docs/HOSTING.md).

```sh
cd landings && pnpm install && pnpm dev
```

**Read [`docs/HOSTING.md`](docs/HOSTING.md) before deploying** — it covers custom
domains, the apex-only recommendation, how to add a `www → apex` redirect (a zone
Redirect Rule, *not* a worker), and the exact Cloudflare token scopes each step
needs. Reference implementations: `surpriseless` and `requoter`.

### Analytics (GA4)

The landing ships with `src/components/GoogleAnalytics.astro` — the ecosystem's
standard GA4 tag with **Consent Mode v2**, geo-gated so the EU/EEA + UK see a
consent banner (analytics denied until accepted) while everyone else is measured
immediately; Google Signals and ad personalization are off (measure-only, never
for ads). It is already imported into `BaseLayout.astro` and renders on every
page **once you set a real ID** — see
[Adjust these placeholders after scaffolding](#adjust-these-placeholders-after-scaffolding).
The landing and its Angular app share one Measurement ID (one per-domain
property), so the landing→app funnel stays intact and in-app hits are tagged
`surface=app`.

## Notes

- The app's `appId` is cast `as SneatApp` because the placeholder id isn't in
  `@sneat/core`'s `SneatApp` union. Once your id is registered (or `SneatApp`
  accepts any string), the cast can be dropped.
- Dependency updates are managed by Renovate via `.github/renovate.json`
  (`extends: github>sneat-co/sneat-renovate-nx`).

## Standards

This is a **Sneat extension** — build it against the shared platform standards:

- **[Sneat extension standards](https://github.com/sneat-co/sneat-libs/blob/main/docs/extension-standards/README.md)** — backend wiring, frontend apps, and UX conventions.
- **[Frontend UX standards](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/README.md)** — cards, buttons, lists, page layout, forms, modals, and loading/empty/error states.
- **[Screen flows & the UI component checklist](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/flows.md)** — read **before** building any form, page, or wizard: it covers how screens connect (entry → action → exit) so they don't end up orphaned.
