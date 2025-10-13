# CLOB 
Central Limit Order Book 

## Prerequisites

- Go 1.22+ (module target 1.25)
- Docker (optional, for running Postgres & Adminer via compose)

## Running

### Run locally with Go

```sh
go run main.go
```

The server listens on `:8080` by default. Override with `PORT` if desired.

### Run using Docker Compose

```sh
docker compose up --build
```

This starts:

- `clob-postgres` (Postgres 15) on `localhost:5432`
- `clob-adminer` (Adminer UI) on `http://localhost:8080`

> The application still defaults to the in-memory repositories. Wire the Postgres modules once you are ready to persist data.

### API Documentation

An OpenAPI spec is available at `docs/openapi.yaml`. Preview it locally with your favourite Swagger UI:

```sh
npx @redocly/cli preview-docs docs/openapi.yaml
```

### Tests

```sh
go test ./...
```

> If module downloads are blocked in your environment, populate `GOMODCACHE` with the required dependencies first.


## Architecture
```mermaid
stateDiagram-v2
    Repository --> Service: is depended by
    Service --> Handler: is depended by
    Handler --> main: is depended by
```


## Orders
```mermaid
stateDiagram-v2
    [*] --> PENDING
    PENDING --> FILLED : matched order
    PENDING --> CANCELLED : user cancels
    FILLED --> [*]
    CANCELLED --> [*]
```
