# PlaceOrdRequestUnion

Request body for placing a live order through the core trading API. Use Preview Order first when available, then submit this only after the user confirms the trade.


## Supported Types

### PlaceOrdRequest1

```go
placeOrdRequestUnion := components.CreatePlaceOrdRequestUnionPlaceOrdRequest1(components.PlaceOrdRequest1{/* values here */})
```

### PlaceOrdRequest2

```go
placeOrdRequestUnion := components.CreatePlaceOrdRequestUnionPlaceOrdRequest2(components.PlaceOrdRequest2{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch placeOrdRequestUnion.Type {
	case components.PlaceOrdRequestUnionTypePlaceOrdRequest1:
		// placeOrdRequestUnion.PlaceOrdRequest1 is populated
	case components.PlaceOrdRequestUnionTypePlaceOrdRequest2:
		// placeOrdRequestUnion.PlaceOrdRequest2 is populated
}
```
