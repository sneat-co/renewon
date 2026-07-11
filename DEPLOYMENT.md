# Deploying RenewOn (renewon.app)

RenewOn's public front door is the static **Astro landing** in [`landings/`](landings/),
deployed to **Cloudflare** (Workers static assets) at the apex `renewon.app`. The
signed-in Angular app is mounted at the root of the same origin and split by
`landings/worker.js`. This file is the quick, RenewOn-specific runbook; the full
routing/permission reference is [`docs/HOSTING.md`](docs/HOSTING.md).

## Deploy = the GitHub Action (the one way)

**Deployment runs in CI, not from your laptop.** Trigger the **"Deploy landings +
app (Cloudflare)"** workflow — it uses the shared `sneat-co/cicd` reusable
workflow with **org-level** Cloudflare credentials (`CLOUDFLARE_API_TOKEN` secret
+ `CLOUDFLARE_ACCOUNT_ID` variable), so **no local `wrangler login` is needed**:

```sh
gh workflow run "Deploy landings + app (Cloudflare)" -R sneat-co/renewon --ref main
gh run watch -R sneat-co/renewon
```

(or GitHub → Actions → *Deploy landings + app (Cloudflare)* → **Run workflow**.)

This is exactly how sibling products (e.g. `remindius`) go live. Local
`wrangler deploy` (below) is only a fallback for someone with their own
Cloudflare token. **Two prerequisites before a run will succeed:**

1. **The app must compile** — CI runs `pnpm build` = landing **+** `nx build
   renewon-app`. Currently the app build fails on **Angular 21.2.18** (a Renovate
   bump; see [Known blockers](#known-blockers)). Fix that first, or the run fails
   at the app step.
2. **`renewon.app` must be an active Cloudflare zone** with the custom domain
   attachable (needs `Zone:DNS:Edit` once — see below).

## At a glance

| Thing | Value |
|-------|-------|
| Cloudflare Worker name (`landings/wrangler.jsonc` → `name`) | `renewon` |
| Apex domain | `renewon.app` |
| Astro `site` (`landings/astro.config.mjs`) | `https://renewon.app` |
| Landing-only build | `cd landings && pnpm install && pnpm run build:landing` |
| Combined build (landing + Angular app) | `cd landings && pnpm build` (needs repo-root `pnpm install` too) |
| Output directory served by the Worker | `landings/dist` |
| Deploy command (local) | `cd landings && npx wrangler deploy --config wrangler.jsonc` |
| CI workflow | `.github/workflows/deploy-landings.yml` (manual `workflow_dispatch`) |

The landing builds cleanly and emits `renewon.app` canonical URLs +
`sitemap-index.xml`. The app build and Cloudflare zone are the remaining work.

## Known blockers

- **App build fails on Angular 21.2.18.** Renovate bumped `@angular/core`
  21.2.9 → 21.2.18 (PR #2); at 21.2.18 the scaffold's
  `inject<XServiceWithSpaceItem>(X_SERVICE)` pattern no longer type-checks
  (`InjectionToken<X>` not assignable to `ProviderToken<X>`) — 4 TS2345 errors in
  the placeholder list scaffold. Sibling `remindius` compiles only because it's
  still on 21.2.9. Fix by either pinning Angular back to 21.2.9 (matches the
  known-good sibling; Renovate will re-propose the bump) or making the inject
  pattern robust to 21.2.18 in the template (see the note in the repo README /
  the sneat-ext-template issue). Until fixed, CI `pnpm build` fails at the app
  step; `pnpm run build:landing` is unaffected.
- **`renewon.app` is not an active Cloudflare zone yet** (does not resolve) — the
  custom domain still needs attaching (one-time, `Zone:DNS:Edit`).

## One-time setup

1. **Repo** — already at `github.com/sneat-co/renewon` (private). CI auth is
   org-level: the `sneat-co` org provides `CLOUDFLARE_API_TOKEN` (secret) and
   `CLOUDFLARE_ACCOUNT_ID` (variable) to the shared `sneat-co/cicd` reusable
   workflow — no per-repo secrets needed.

2. **Ensure `renewon.app` is an active Cloudflare zone** (domain registered,
   nameservers pointed at Cloudflare). If not, add the zone in the dashboard first.
   Registrar/DNS for Sneat domains is handled via the `hostme` workflow.

3. **Attach the apex as a Custom Domain.** The Worker serves the apex via a
   Cloudflare **Custom Domain** (Cloudflare manages the proxied DNS record + TLS
   cert). Either:
   - **Dashboard:** Workers & Pages → `renewon` worker → Settings → Domains &
     Routes → Add → Custom Domain → `renewon.app`; **or**
   - **CLI:** `wrangler deploy` attaches the `custom_domain` route from
     `wrangler.jsonc` — but only with a token carrying `Zone:DNS:Edit` (a plain
     `wrangler login` OAuth token cannot create custom domains).

   Apex-only is intentional — no `www` custom domain. If `www → apex` is wanted,
   add a zone **Redirect Rule** (not a second custom domain, not Worker code);
   steps in [`docs/HOSTING.md`](docs/HOSTING.md).

## Deploy

**Via CI (preferred):** run the **Deploy landings + app (Cloudflare)** Action
(`workflow_dispatch`). Once stable, switch its trigger to
`push: { branches: [main], paths: [landings/**, apps/**, libs/**] }`.

**Locally (once the custom domain exists and wrangler is authed):**
```sh
cd landings
pnpm build                                  # or build:landing for landing-only
npx wrangler deploy --config wrangler.jsonc
```

## Verify

```sh
curl -sI https://renewon.app/ | head -n 1                 # -> HTTP/2 200
curl -s  https://renewon.app/ | grep -o 'All your renewals[^<]*'
curl -sI https://renewon.app/sitemap-index.xml | head -n 1
```

## Token scopes (quick reference)

| Action | Needs |
|--------|-------|
| Deploy worker + upload assets | `Workers Scripts:Edit` |
| Attach a Custom Domain / create DNS record | `Zone:DNS:Edit` |
| Create a `www → apex` Redirect Rule | `Zone → Dynamic Redirect:Edit` |

## Still to set before launch

- Real **GA4 Measurement ID** for `renewon.app` — replace the `G-XXXXXXXXXX`
  placeholder in `landings/src/layouts/BaseLayout.astro` (and the app
  environment). Registered in `sneat-ops/data/ga-properties.json`. Until then GA
  is inert.
- Optional: a proper OG image at `landings/public/og.png` (referenced by
  `BaseLayout.astro`).
