# UpdateWatchlistRequestUnion

Request body for partially updating a watchlist. Include at least one of `name`, `add_symbols`, or `remove_symbols`.


## Supported Types

### UpdateWatchlistRequest1

```go
updateWatchlistRequestUnion := components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest1(components.UpdateWatchlistRequest1{/* values here */})
```

### UpdateWatchlistRequest2

```go
updateWatchlistRequestUnion := components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest2(components.UpdateWatchlistRequest2{/* values here */})
```

### UpdateWatchlistRequest3

```go
updateWatchlistRequestUnion := components.CreateUpdateWatchlistRequestUnionUpdateWatchlistRequest3(components.UpdateWatchlistRequest3{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch updateWatchlistRequestUnion.Type {
	case components.UpdateWatchlistRequestUnionTypeUpdateWatchlistRequest1:
		// updateWatchlistRequestUnion.UpdateWatchlistRequest1 is populated
	case components.UpdateWatchlistRequestUnionTypeUpdateWatchlistRequest2:
		// updateWatchlistRequestUnion.UpdateWatchlistRequest2 is populated
	case components.UpdateWatchlistRequestUnionTypeUpdateWatchlistRequest3:
		// updateWatchlistRequestUnion.UpdateWatchlistRequest3 is populated
}
```
