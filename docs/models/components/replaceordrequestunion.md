# ReplaceOrdRequestUnion

Request body for replacing an open order through the core trading API. Use this when the user changes price, quantity, stop price, or time-in-force before the order fully fills.


## Supported Types

### ReplaceOrdRequest1

```go
replaceOrdRequestUnion := components.CreateReplaceOrdRequestUnionReplaceOrdRequest1(components.ReplaceOrdRequest1{/* values here */})
```

### ReplaceOrdRequest2

```go
replaceOrdRequestUnion := components.CreateReplaceOrdRequestUnionReplaceOrdRequest2(components.ReplaceOrdRequest2{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch replaceOrdRequestUnion.Type {
	case components.ReplaceOrdRequestUnionTypeReplaceOrdRequest1:
		// replaceOrdRequestUnion.ReplaceOrdRequest1 is populated
	case components.ReplaceOrdRequestUnionTypeReplaceOrdRequest2:
		// replaceOrdRequestUnion.ReplaceOrdRequest2 is populated
}
```
