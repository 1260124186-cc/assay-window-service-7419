# Assay Window Service

Assay Window Service is a small HTTP service for laboratory teams that collect
instrument observations during an assay run. It accepts raw readings, applies a
channel-specific reference profile, and returns time-window summaries of the
normalized measurements.

The service is intentionally self-contained. It uses an in-memory store and
does not need a database or third-party service.

## Capabilities

- Register or replace a reference profile for an instrument channel.
- Submit observations for an assay and normalize them with the active profile.
- Query a time window to obtain count, minimum, maximum, and average values.

## Layout

```text
cmd/server/          HTTP server entry point
internal/domain/     Assay entities and shared validation errors
internal/store/      Concurrent in-memory observation storage
internal/service/    Ingestion, normalization, and window aggregation rules
internal/httpapi/    JSON request parsing and response handling
```

## Run

```bash
go run ./cmd/server
```

The server listens on `:8080` by default. Set `ASSAY_ADDR` to use another
address.

## API

```text
PUT  /profiles/{channel}
POST /assays/{assay}/readings
GET  /assays/{assay}/windows?channel=<channel>&from=<RFC3339>&to=<RFC3339>
GET  /healthz
```

Create a profile before submitting a reading. A profile has an offset, scale,
and inclusive lower and upper acceptable bounds for normalized values.

## Build And Test

```bash
go build ./...
go test ./...
```
