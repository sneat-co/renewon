# renewon

RenewOn implementation repository. It owns the standalone app and the
host-facing `@sneat/extension-renewon` runtime package.

The public `@sneat/extension-renewon-contract` package is owned and released
by [`ext-renewon`](../ext-renewon). Runtime consumers use providers and route
arrays from the package root; extension libraries use contract tokens.

## Development

```sh
pnpm nx run-many -t lint test build
```

## Funnel channels

Runtime user-flow hand-offs this product takes part in — how it feeds, and is
fed by, the rest of the Sneat ecosystem. Canonical map (all products, chains
and statuses): [backstage `docs/architecture/funnel-map.md`](https://github.com/sneat-co/backstage/blob/main/docs/architecture/funnel-map.md); [the record format](https://github.com/sneat-co/backstage/blob/main/docs/standards/funnel-channels-format.md).

These are **not** spec dependencies — see this product's backstage Idea doc
(`Related Ideas`) for those. Rows are verbatim excerpts of the canonical map;
edit them there, not here.

### Outbound

| ID | Source | Target | Channel | Trigger | Payload | Acquisition role | Status | Evidence |
|---|---|---|---|---|---|---|---|---|
| FC-renewon-calendarius-01 | renewon | calendarius | consented-save-dates | User approves a discovered renewal | Renewal/expiry date as a happening | acquires:sneat-app — renewer | planned | [`renewon` idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/renewon.md) consented-save routing; repo is a scaffold |
| FC-renewon-assetus-01 | renewon | assetus | consented-save-things | User approves a discovered renewed thing | Asset record | acquires:sneat-app — renewer | planned | [`renewon` idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/renewon.md); repo is a scaffold |
| FC-renewon-contactus-01 | renewon | contactus | consented-save-counterparties | User approves a discovered counterparty | contactus contact (company) | acquires:sneat-app — renewer | planned | [`renewon` idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/renewon.md); repo is a scaffold |
| FC-renewon-remindius-01 | renewon | remindius | renewal-nudge-to-responsibility | User approves a renewal that needs chasing | Reminder/responsibility (`sourceProduct=renewon`) | acquires:remindius — renewer | planned | [`renewon` idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/renewon.md): renewal, expiry and failed-payment nudges "ride on" Remindius |
