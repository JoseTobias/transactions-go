# Transactions API

A Go HTTP API for creating accounts and recording signed financial transactions in PostgreSQL.

## Requirements

To run the containers, install Docker with Docker Compose. For local development and tests, install Go 1.27.5. Integration tests also require a running Docker daemon.

## Quick start

Run the application from the project root:

```sh
./run
```

The API will be available at `http://localhost:8080`.

Check the application health:

```sh
curl -i http://localhost:8080/health
```

View application logs (press Ctrl+C to stop following):

```sh
docker compose logs -f api
```

Stop the application:

```sh
docker compose down
```

The PostgreSQL volume persists across restarts.

The script builds the API, starts PostgreSQL, runs migrations and waits for healthy services. To use different host ports, set `APP_PORT` and `POSTGRES_PORT` in a local `.env` file or in the shell. The API still listens on port 8080 inside the container.

## Running the API locally

Start PostgreSQL with `docker compose up -d --wait postgres`. Copy `.env.example` to `.env`, adjust the values if needed, then run `go run ./cmd/server`. The local server connects to the host port of PostgreSQL. Stop it with Ctrl+C.

## Environment variables

| Variable | Description | Compose default | Local use |
|---|---|---|---|
| APP_PORT | HTTP port | 8080 | Server port |
| POSTGRES_HOST | Database host | postgres | localhost |
| POSTGRES_PORT | Database port | 5432 | Host port |
| POSTGRES_USER | Database user | postgres | Database user |
| POSTGRES_PASSWORD | Database password | postgres | Database password |
| POSTGRES_DB | Database name | transactions | Database name |
| POSTGRES_SSLMODE | PostgreSQL SSL mode | disable | Connection SSL mode |

Example credentials are for local development only. Compose fixes the API's internal database host and port.

## API endpoints

### Health

`GET /health` returns 200 with an empty body.

```sh
curl -i http://localhost:8080/health
```

### Create an account

`POST /accounts` returns 201 with the account ID and document number. Duplicate documents return 409.

```sh
curl -i http://localhost:8080/accounts \
  -H 'Content-Type: application/json' \
  -d '{"document_number":"12345678900"}'
```

Example response

```json
{"account_id":42,"document_number":"12345678900"}
```

### Retrieve an account

`GET /accounts/{id}` returns 200 with the same account representation, or 404 when missing. Replace the example ID with the ID returned by creation.

```sh
curl -i http://localhost:8080/accounts/42
```

```json
{"account_id":42,"document_number":"12345678900"}
```

### Create a transaction

`POST /transactions` returns 201. Replace the account ID with the returned ID.

```sh
curl -i http://localhost:8080/transactions \
  -H 'Content-Type: application/json' \
  -d '{"account_id":42,"operation_type_id":1,"amount":123.45}'
```

Example response

```json
{"transaction_id":1,"account_id":42,"operation_type_id":1,"amount":-123.45,"event_date":"2026-01-01T12:00:00Z"}
```

| ID | Operation | Stored sign |
|---|---|---|
| 1 | Normal Purchase | Negative |
| 2 | Purchase with Installments | Negative |
| 3 | Withdrawal | Negative |
| 4 | Credit Voucher | Positive |

Amounts must be positive plain decimal numbers with at most two fractional digits. The service stores signed integer cents using `int64`, avoiding floating-point rounding.

## Error handling

Errors use a JSON envelope, for example

```json
{"error":{"code":"ACCOUNT_NOT_FOUND","message":"Account not found"}}
```

The API returns 400 for malformed requests or path IDs, 404 for missing accounts, 409 for duplicate accounts, 413 for oversized bodies, 422 for invalid business values and 500 for unexpected errors.

## Architecture

Handlers decode HTTP requests and map errors to responses. Services coordinate domain validation and persistence. Domain types define business rules and API contracts. Repositories map domain values to GORM models. PostgreSQL enforces uniqueness, foreign keys and transaction constraints.

The database resolves concurrent account creation through a unique constraint. Contexts propagate from HTTP requests to repository operations. The server shuts down gracefully on termination and closes its connection pool. GORM manages persistence and startup migrations.

## Testing

```sh
go vet ./...
go vet -tags=integration ./...
go test -race -count=1 ./...
./run-integration
```

Unit tests use table-driven cases and manual mocks. Integration tests use the integration build tag and Testcontainers with isolated PostgreSQL instances. The script enables the race detector and defaults `DOCKER_API_VERSION` to 1.47 to work around observed Docker Desktop port mapping behavior. Override it in the shell when needed. Ryuk remains enabled.

Combined coverage can be collected with

```sh
DOCKER_API_VERSION=1.47 go test \
  -race \
  -count=1 \
  -tags=integration \
  -coverpkg=./internal/... \
  -coverprofile=coverage.out \
  ./...

go tool cover -func=coverage.out
```
