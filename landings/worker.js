// Edge router for the single renewon.app origin.
//
//   reserved public path -> landing (static asset, or its own 404)
//   everything else       -> root-mounted Angular SPA (index.app.html shell)
//
// The landing owns `/` (index.html); the Angular app is mounted at the root and
// its SPA shell is stored as index.app.html so the two never collide. See
// backstage ADR 0001 and sneat-libs docs/extension-standards/routing-and-deployment.md.
//
// Canonical reserved-path contract: @sneat/core reserved-public-path.ts. Inlined
// here to keep this Worker dependency-free — KEEP IN SYNC with that source.

// Locale codes whose /{locale}/* subtree is landing content. Explicit list, NOT
// "any two-letter segment": /my (the personal dashboard) is also two letters and
// must stay an application route.
//
// KEEP IN SYNC with `langs` in src/i18n/languages.ts. A locale that ships there
// but is missing here doesn't 404 — it falls through to the SPA and answers 200
// with the app shell, so the landing looks "deployed" while being unreachable.
const RESERVED_LOCALES = ['en', 'ru'];

function isReservedPublicPath(pathname) {
  let p = pathname || '/';
  if (p.length > 1 && p.endsWith('/')) p = p.replace(/\/+$/, '') || '/';
  if (p === '/') return true;
  if (RESERVED_LOCALES.includes(p.split('/')[1])) return true;
  if (p === '/static' || p.startsWith('/static/')) return true;
  if (p === '/.well-known' || p.startsWith('/.well-known/')) return true;
  if (p === '/robots.txt') return true;
  if (/^\/sitemap[-\w]*\.xml$/.test(p)) return true;
  if (p === '/favicon.ico' || p === '/favicon.svg') return true;
  if (p === '/manifest.webmanifest') return true;
  return false;
}

/**
 * Fetch a static asset by path, following the one redirect Cloudflare Assets
 * issues for html_handling (`/foo.html` -> `/foo`), so callers get the document
 * rather than a 307.
 */
async function fetchAsset(env, origin, path, request) {
  let res = await env.ASSETS.fetch(new Request(new URL(path, origin), request));
  if (res.status >= 301 && res.status <= 308) {
    const loc = res.headers.get('location');
    if (loc) {
      res = await env.ASSETS.fetch(new Request(new URL(loc, origin), request));
    }
  }
  return res;
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    const p = url.pathname;

    // Legacy /pwa/* backward compatibility -> root-mounted route (permanent).
    if (p === '/pwa' || p.startsWith('/pwa/')) {
      url.pathname = p.slice('/pwa'.length) || '/';
      return Response.redirect(url.toString(), 301);
    }

    // Legacy flat privacy page moved under /{locale}/* -> permanent redirect
    // (predates the locale routing model; without this it'd fall to the app).
    if (p === '/privacy' || p === '/privacy/') {
      url.pathname = '/en/privacy';
      return Response.redirect(url.toString(), 301);
    }

    // English is the default locale and its home is the bare root, so `/en/` is
    // a duplicate front door: 301 it to `/`. Only the locale INDEX folds away —
    // `/en/privacy` keeps its prefix (that prefix separates landing space from
    // the root-mounted app).
    if (p === '/en' || p === '/en/') {
      url.pathname = '/';
      return Response.redirect(url.toString(), 301);
    }

    // Serve a matching static asset: landing pages + the app's JS/CSS/assets.
    const res = await env.ASSETS.fetch(request);
    if (res.status !== 404) return res;

    // Asset miss. Reserved public space never falls back to the app shell — a
    // missing landing page or static file 404s as itself. Serve the landing's
    // own 404 page for document requests so it 404s in the site's own clothes;
    // a missing asset (image, css) still gets the bare 404 it deserves.
    if (isReservedPublicPath(p)) {
      if (!request.headers.get('accept')?.includes('text/html')) return res;
      // Answer in the language of the URL asked for: /ru/nope 404s in Russian.
      // Falls back to the root 404 (English — the default owns the root, so
      // there is deliberately no /en/404.html).
      const seg = p.split('/')[1];
      const locale = RESERVED_LOCALES.includes(seg) ? seg : null;
      let page = null;
      if (locale && locale !== 'en') {
        const localised = await fetchAsset(
          env,
          url.origin,
          `/${locale}/404.html`,
          request,
        );
        if (localised.status !== 404) page = localised;
      }
      if (!page) page = await fetchAsset(env, url.origin, '/404.html', request);
      return page.status === 404
        ? res
        : new Response(page.body, { status: 404, headers: page.headers });
    }

    // Application deep link (e.g. /space/..., /my, /login) -> serve the Angular
    // SPA shell as 200 at the REQUESTED url, following any html_handling redirect
    // (Cloudflare Assets rewrites `/index.app.html` -> `/index.app`).
    const shellUrl = new URL('/index.app.html', url.origin);
    let shell = await env.ASSETS.fetch(new Request(shellUrl, request));
    if (shell.status >= 301 && shell.status <= 308) {
      const loc = shell.headers.get('location');
      if (loc) {
        shell = await env.ASSETS.fetch(
          new Request(new URL(loc, url.origin), request),
        );
      }
    }
    return new Response(shell.body, { status: 200, headers: shell.headers });
  },
};
