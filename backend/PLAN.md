# RenewOn backend — implementation plan

Persisted renewal CRUD for RenewOn. Grounded in the sneat backend patterns
(`sneat-mod-template`, `gameboard/backend`, `sneat-go/pkg/modules/*`).

## Why a backend is needed

Firestore security rules (`sneat-firebase/firebase/firestore.rules`) allow only
`list, read` on `spaces/{space}/**` — **client writes are denied**; all writes go
through the backend (admin SDK, which bypasses rules). This mirrors the frontend
scaffold, where every mutation POSTs to `SneatApiService`. So:

- **Writes** (create / update / delete renewal) → backend endpoints.
- **Reads** (list / watch renewals) → the frontend reads Firestore directly
  (rules already permit space-members to read). The backend does **not** need a
  list/query endpoint — which also sidesteps that the prod dalgo DB
  (`dalgo2memcachegae`) supports Get/Set/Exists but not queries.

Canonical location: `spaces/{spaceID}/ext/renewon/renewals/{renewalID}`.

## Architecture (matches gameboard)

- `renewon/backend/` — in-repo Go module, `module github.com/sneat-co/renewon/backend`.
  - `renewon/` package: `dto.go`, `store.go` (port), `store_dalgo.go` (dalgo→Firestore),
    `service.go`, `handlers.go` (HTTP + `UserIdentity` bearer-token auth).
  - `cmd/renewond/main.go` — standalone dev/E2E server (in-memory dalgo by
    default; Firestore when `FIRESTORE_EMULATOR_HOST` is set), DEV identity stub.
- **Production** wires the module into the shared API: `sneat-go/pkg/modules/renewon`
  supplies the real Firebase-token→space-membership `UserIdentity` adapter and
  registers the module; prod deploy is the existing sneat-go server (no per-service
  Docker). The frontend's `SneatApiService` already targets that API.

## Data model — `IRenewalDbo` (mirrors the frontend contract to add)

`title` (req), `counterpartyID?` (contactus ref), `renewalDate` (req, ISO),
`expiryDate?`, `amount?` {value,currency}, `autoRenew?: bool|unknown`,
`status: active|overdue|cancelled|done`, `paymentRisk?: bool`, `documentID?`,
`assetID?`, plus `IWithCreated` / space IDs. Grouping (upcoming / overdue /
failed-payment / price-change) is a **frontend** concern over the read stream.

## Endpoints (`/v0/api4renewon/...`, authorized)

- `POST renewals/create` — validate + `Set` the renewal doc; returns id+brief+dbo.
- `POST renewals/update` — partial update by id.
- `POST renewals/delete` — delete by id.

Auth: `requireUser` (Firebase bearer token) + space-membership check before write.

## Task breakdown (verifiable increments)

1. **Skeleton** (this commit) — module + `const4renewon` + `api4renewon` health
   route + `module.go` + `cmd/renewond`. `go build ./...` green. ← DONE
2. **Renewal DTO + validation** (`dto4renewon`) + unit tests.
3. **dalgo store** — `store_dalgo.go` create/get/delete at the canonical key +
   tests against `dalgo2memory`.
4. **Service + handlers** — create/update/delete over the store, `UserIdentity`
   auth, JSON decode/validate; handler tests with a stub identity (TDD).
5. **`cmd/renewond`** — in-memory + Firestore-emulator wiring; a smoke/E2E test
   (`firebase emulators:exec`), mirroring gameboard.
6. **Prod wiring** — `sneat-go/pkg/modules/renewon` (Firebase-token identity
   adapter, module registration); build sneat-go.
7. **Deploy** sneat-go; confirm `/v0/api4renewon/renewals/create` reachable.
8. **Frontend** — `contract`: `IRenewalDbo`/`IRenewalContext` + `RENEWAL_*`
   requests; `internal`: `RenewalService extends ModuleSpaceItemService` (writes
   via the endpoints, reads via `watchModuleSpaceItems('renewals')`); DI bind;
   `renewal-dashboard` page (grouping + empty/loading states, manual add form);
   route `renewals` as the space default; space-menu entry. Follow the
   screen-flow checklist. `nx build renewon-app` green.

## Notes

- `sneat-mod-template/customize.sh` uses BSD `sed -i ''`; on Linux patch to GNU
  `sed -i` before running (same as the frontend template did).
- TDD throughout (the gameboard backend is heavily `*_test.go`); run `go fmt`,
  `golangci-lint`, `go build`, `go test ./...` per the repo Go standards before
  commits.
