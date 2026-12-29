# AGENTS.md

## What this repo is
XWave (xmatch) is an astronomical cross-match product. Its main flows are single and bulk cone searches, catalog metadata and light-curve lookups through the HTTP API and web UI, and offline ingestion of catalog files into HEALPix-indexed SQLite databases. The backend uses Go 1.26, Gin, actor-based indexing pipelines, SQLC, SQLite, and HEALPix C++; the frontend uses Next.js, React, TypeScript, Ant Design, and Tailwind. Devenv provides the reproducible development environment.

## Architecture
- `service/cmd/` and `service/internal/app/` - entry points and dependency/configuration wiring for the `server` and `indexer`; keep composition here.
- `service/internal/api/` - Gin routes, request parsing, response serialization, and HTTP tests; domain logic belongs in `service/internal/search/`.
- `service/internal/search/` - cone-search, metadata, and light-curve services.
- `service/internal/catalog/` and `service/internal/catalog_indexer/` - catalog-specific schemas/conversions and generic actor-based readers, indexers, writers, and pipelines. See [Adding a New Catalog](ADD_NEW_CATALOG.md).
- `service/internal/db/` and `service/internal/repository/` - migrations and SQLC query definitions, plus the repository data-access boundary and its generated models/queries.
- `ui/` - Next.js App Router interface, server route handlers, and generated API types. See the [UI README](ui/README.md).
- `healpix/` and `deploy/` - the HEALPix Go/SWIG submodule and deployment assets; see their respective READMEs ([HEALPix](healpix/README.md), [deployment](deploy/README.md)).

## Key constraints
- Run Go builds and tests inside Devenv. It supplies the HEALPix/CFITSIO CGO environment and initializes the submodule and SWIG bindings on shell entry.
- SQLite access goes through `service/internal/repository/`. Change schema and queries in `service/internal/db/`, then run `cd service/internal/db && sqlc generate`; never hand-edit generated `db.go`, `models.go`, or `*.sql.go` files.
- Treat generated files as outputs: regenerate Swagger with `xwave-docs`, UI API types with `cd ui && yarn generate:types`, and mocks with `xwave-mock`. Do not manually edit their generated outputs.

## Conventions
- Format Go with `gofmt`; tests use Testify and live beside the code. Run focused package tests while iterating, then `xwave-test` (includes the race detector) and `cd service && golangci-lint run ./...` before finishing backend changes.
- Add sequentially numbered `.up.sql`/`.down.sql` migration pairs. Database-backed behavior needs an appropriate integration test (`*_integration_test.go`).
- New or changed endpoints need API handler coverage and regenerated Swagger/UI types.
- UI work uses Yarn 1 (`yarn.lock` only). Run `yarn test`, `yarn lint`, and `yarn knip` from `ui/`; use Prettier for formatting.

## Where to start
- **Setup, builds, and commands:** follow the [repository overview and command reference](README.md); enter the environment with `devenv shell`.
- **Adding a catalog:** follow [ADD_NEW_CATALOG.md](ADD_NEW_CATALOG.md) end to end, including migrations, SQLC generation, registration switches, and tests.
- **Changing the API:** trace `service/internal/api/routes.go` → handlers → `service/internal/search/` → repository; consult the [OpenAPI spec](service/docs/swagger.yaml) for the current contract.
- **Fixing a bug:** reproduce it in the nearest package test before changing behavior, then run the broader relevant suite.
- **Working on the UI or deployment:** start with the [UI README](ui/README.md) or [deployment guide](deploy/README.md), respectively.

## Do not touch without asking
- `healpix/` - third-party submodule plus generated SWIG/C++ bindings. Routine initialization is fine; ask before modifying the source, bindings, or submodule revision.
- `deploy/` and production databases, configuration, or releases - changes and operations that affect production require explicit human approval; see the [deployment strategy](deploy/README.md).
