# CancelOrdRequestUnion

Request body for canceling an open order through the core trading API. Use this when the user wants to stop an order that has not fully filled.


## Supported Types

### CancelOrdRequest1

```go
cancelOrdRequestUnion := components.CreateCancelOrdRequestUnionCancelOrdRequest1(components.CancelOrdRequest1{/* values here */})
```

### CancelOrdRequest2

```go
cancelOrdRequestUnion := components.CreateCancelOrdRequestUnionCancelOrdRequest2(components.CancelOrdRequest2{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch cancelOrdRequestUnion.Type {
	case components.CancelOrdRequestUnionTypeCancelOrdRequest1:
		// cancelOrdRequestUnion.CancelOrdRequest1 is populated
	case components.CancelOrdRequestUnionTypeCancelOrdRequest2:
		// cancelOrdRequestUnion.CancelOrdRequest2 is populated
}
```
