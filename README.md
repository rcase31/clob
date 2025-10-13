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
