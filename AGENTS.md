# AGENTS.md

## Project overview

This is a Go API for searching furniture products and retrieving product metadata, price history, matching products, and
source page links. It exposes an HTTP router locally and runs through AWS Lambda/API Gateway in deployed environments.

- Module: `furniture-search-api`
- Go: see `go.mod` (`go 1.26.2`)
- Main runtime: `cmd/api/main.go`
- Database: PostgreSQL via `pgx/v5`
- AWS integrations: Lambda, S3, Secrets Manager, and optional RDS IAM authentication
- HTTP: `gorilla/mux`, plus `aws-lambda-go-api-proxy`

## Repository layout

- `cmd/api/` — application entry point, router construction, local HTTP server, and Lambda adapter
- `cmd/dbcheck/` — database connectivity diagnostic command
- `internal/handlers/` — HTTP request parsing and JSON/error responses
- `internal/services/` — application/service logic and composition of repository/page operations
- `internal/repositories/` — PostgreSQL queries and AWS RDS IAM token handling
- `internal/models/` — API and domain data structures
- `internal/config/` — environment/configuration loading
- `internal/helpers/` — logging and HTTP response helpers
- `internal/middleware/` — request ID and logging middleware
- `internal/errors/` — custom domain errors

Follow the existing dependency direction: **handler → service interface → repository/page service implementation**. Keep
transport concerns in handlers, business logic in services, and SQL/AWS operations in repositories/services.

## Commands

Run from the repository root:

```powershell
go mod download
go fmt ./...
go vet ./...
go test ./...
go build ./cmd/api
go run ./cmd/api
```

There are currently no checked-in `_test.go` files. Run the smallest relevant package test/build while changing code,
then run `go test ./...` before completing work.

For the database connectivity check:

```powershell
go run ./cmd/dbcheck
```

Local HTTP mode requires `LOCAL=1`; the server listens on port `8080`. A PostgreSQL connection is established during
router construction, so database configuration is required even for unrelated local checks.

The configured Air command in `.air.toml` contains a possible legacy path issue; the direct commands above are the
source of truth.

## Environment variables

Never add real credentials or secrets to source control. `local.env` is gitignored and may be used for local
development.

Database:

- `PG_HOST`, `PG_PORT`, `PG_USER`, `PG_PASSWORD`, `PG_DATABASE`, `PG_SSLMODE`
- `DB_MAX_CONNS`, `DB_MIN_CONNS`
- `DATABASE_CREDENTIALS_TYPE`: `rds_iam`, `secrets_manager`, or unset
- `DATABASE_CREDENTIALS_SECRET_NAME`: required for `secrets_manager`
- `DB_AWS_REGION`, `DB_IAM_REFRESH_LEAD_TIME`

AWS/local runtime:

- `LOCAL=1` for the local HTTP server
- `FRONTEND_ORIGINS` for CORS origins
- `S3_REGION`, `CRAWLER_STORAGE_S3_BUCKET`, `MINIMIZED_PAGES_S3_BUCKET`
- `AWS_REGION` or `AWS_DEFAULT_REGION` for AWS SDK configuration
- `LOG_LEVEL=DEBUG` and `LOG_STRUCTURE=text` are supported logging overrides

Database defaults are localhost/postgres-style values. See `internal/config/database.go` for exact fallbacks.

## API conventions

Routes are registered in `getRouter()` in `cmd/api/main.go`. Existing endpoints use `/products` and `/products/*` paths.

- Use `net/http` status constants.
- Validate required query parameters and JSON bodies in handlers.
- Use `helpers.NormalizeEncodedURL` for URL query parameters where URL normalization is required.
- Return JSON through `helpers.WriteJSONResponse` and `helpers.WriteJSONErrorResponse`.
- Preserve typed error handling; `customerrors.ProductNotFoundError` should map to `404`.
- Use request context for repository, service, and AWS calls.
- Include useful fields in structured logs, but do not log passwords or secrets.

## Coding and change conventions

- Format all Go code with `gofmt` (`go fmt ./...` is acceptable).
- Use existing short package/type naming and interface-at-consumer style.
- Preserve imports and package structure; internal packages use the module import path.
- Use `%w` for wrapping errors returned through an implementation boundary.
- Keep SQL parameterized. Use pgx query arguments rather than concatenating values.
- Do not expose raw database or AWS errors to API clients; log them and return a generic response where appropriate.
- Avoid unrelated refactors and generated or IDE-only files.
- Add tests alongside changed packages using standard `testing`; name test files `*_test.go`.
- For context-aware database/AWS operations, accept `context.Context` and propagate cancellation/timeouts.

## Database and SQL

The repository executes PostgreSQL queries directly with pgx; there is no migration framework in this repository. If a
change depends on a schema or extension (for example trigram/full-text search), verify those assumptions against the
existing database and document required schema setup.

RDS IAM support must retain SSL/TLS for connections and refresh credentials before token expiry. Be cautious when
changing `internal/repositories/postgres.go` or RDS IAM refresh behavior.

## Docker and deployment

The Docker image builds `./cmd/api` with `lambda.norpc` for AWS Lambda and uses the provided AL2023 Lambda runtime. The
image target is Linux ARM64.

Deployment is triggered by pushes to `main` or manual workflow dispatch via `.github/workflows/cd.yml`. It builds and
pushes `furniture-helper/furniture-search-api` to ECR.

Do not manually change Lambda bootstrap packaging or Docker target architecture without confirming the AWS deployment
contract.

## Validation checklist

Before finishing a code change:

1. Run `gofmt` or `go fmt ./...`.
2. Run `go test ./...`.
3. Run `go vet ./...`.
4. Run `go build ./cmd/api`.
5. If routes or HTTP behavior changed, verify representative success and error responses locally or through targeted
   tests.
6. Confirm no `.env`, credentials, AWS secrets, or local database values were added.
