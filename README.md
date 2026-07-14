# renewon

RenewOn implementation repository. It owns the standalone app and the
host-facing `@sneat/extension-renewon` runtime package.

The public `@sneat/extension-renewon-contract` package is owned and released
by [`ext-renewon`](../ext-renewon). Runtime consumers use providers and route
arrays from the package root; extension libraries use contract tokens.

```sh
pnpm nx run-many -t lint test build
```
