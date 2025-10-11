# CLOB 
Central Limit Order Book 

## Running

### Run with go
```sh
go run main.go
```
### Run on docker


### Dependencies
* SQLite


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

