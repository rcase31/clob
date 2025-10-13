# CLOB 
Central Limit Order Book 

## Prerequisites

- Go 1.22+ (module target 1.25)

## Running

### Run with Go
The server listens on `:8080` by default. Override with `PORT` if desired.

```sh
go run main.go
```

### Run with Vscode

There's a configuration [in place](./.vscode/launch.json), so just hit run. 


### API Documentation

An OpenAPI spec is available at [docs](./docs/openapi.yaml)`. Preview it locally with your favourite Swagger UI.

### Tests
There's an integration test under [tests](./tests/http_integration_test.go).
```sh
go test ./...
```

## Architecture
The app uses fx for dependency injection, and the following diagram ilustrates the dependency between layers.

```mermaid
stateDiagram-v2
    Repository --> Service: is depended by
    Service --> Handler: is depended by
    Handler --> main: is depended by
```

## Orders
Orders will have the following status.
```mermaid
stateDiagram-v2
    [*] --> PENDING
    PENDING --> FILLED : matched order
    PENDING --> CANCELLED : user cancels
    FILLED --> [*]
    CANCELLED --> [*]
```
