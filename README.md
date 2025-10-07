# CLOB 
Central Limit Order Book 

## Orders
```mermaid
stateDiagram-v2
    [*] --> PENDING
    PENDING --> FILLED : matched order
    PENDING --> CANCELLED : user cancels
    FILLED --> [*]
    CANCELLED --> [*]
```
