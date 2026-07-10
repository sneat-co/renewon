# Deploying RenewOn (renewon.app)

RenewOn's public front door is the static **Astro landing** in [`landings/`](landings/),
deployed to **Cloudflare** (Workers static assets) at the apex `renewon.app`. The
signed-in Angular app is mounted at the root of the same origin and split by
`landings/worker.js`. This file is the quick, RenewOn-specific runbook; the full
routing/permission reference is [`docs/HOSTING.md`](docs/HOSTING.md).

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

The landing already builds cleanly and emits `renewon.app` canonical URLs +
`sitemap-index.xml`. What remains is Cloudflare account wiring, which needs
credentials this environment does not have.

## Current status / blockers

- **`wrangler` is not authenticated here** (`wrangler whoami` → not logged in), so
  no deploy was attempted from this session.
- **The `renewon` GitHub repo does not exist yet** under `github.com/sneat-co`, so
  CI can't run. Create it and push (see below).
- **`renewon.app` must be an active zone** in the Sneat Cloudflare account before a
  custom domain can be attached.

## One-time setup

1. **Create the GitHub repo and push** (from this repo root):
   ```sh
   gh repo create sneat-co/renewon --private --source=. --remote=origin --push
   ```
   CI auth is org-level: the `sneat-co` org provides `CLOUDFLARE_API_TOKEN`
   (secret) and `CLOUDFLARE_ACCOUNT_ID` (variable) to the shared
   `sneat-co/cicd` reusable workflow — no per-repo secrets needed.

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
