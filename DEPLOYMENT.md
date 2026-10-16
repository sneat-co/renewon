# Deploying RenewOn (renewon.app)

RenewOn's public front door is the static **Astro landing** in [`landings/`](landings/),
deployed to **Cloudflare** (Workers static assets) at the apex `renewon.app`. The
signed-in Angular app is mounted at the root of the same origin; the split is
assets-only (no Worker script): `landings/public/_redirects` + the SPA fallback in
`landings/wrangler.jsonc`. This file is the quick, RenewOn-specific runbook; the full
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
Cloudflare token.

**Prerequisite: `renewon.app` must be an active Cloudflare zone** with the custom
domain attachable (needs `Zone:DNS:Edit` once — see below). This is the only real
blocker to a first deploy; `remindius` had the same one-time setup.

> **On the app build:** CI runs `pnpm build` = landing **+** `nx build
> renewon-app`. Locally in the dev sandbox that `nx build` fails with TS2345 in
> the placeholder list scaffold — but this reproduces on the **pristine template**
> and on `remindius` too, and **CI builds all of them fine** (remindius is live
> with working app routes `/login`, `/my` → 200). So it's a local
> dependency-resolution discrepancy, **not** a deploy blocker. If a CI run ever
> does fail at the app step, align this repo's `@angular/*` and `@sneat/*`
> versions with `remindius`'s known-good set (this repo's lockfile was reconciled
> to newer versions during bootstrap).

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
`sitemap-index.xml`. The Cloudflare zone is the remaining work before deploy.

## Known blockers

- **`renewon.app` is not an active Cloudflare zone yet** (does not resolve) — the
  custom domain still needs attaching (one-time, `Zone:DNS:Edit`). This is the
  single thing standing between here and a first deploy.

Non-blocker, for the record: local `nx build renewon-app` fails with TS2345 in
the placeholder list scaffold, but this reproduces on the pristine
`sneat-ext-template` and on the live `remindius`, and CI builds all of them — so
it does not gate deployment (see the note above and `sneat-ext-template` PR #5).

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
   add a zone **Redirect Rule** (not a second custom domain, not routing code);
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
