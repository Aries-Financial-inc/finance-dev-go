# StockScreenerRequestUnion

Request body for POST /v1/stock/screener. At least one of clauses or groups must be non-empty.


## Supported Types

### StockScreenerRequest1

```go
stockScreenerRequestUnion := components.CreateStockScreenerRequestUnionStockScreenerRequest1(components.StockScreenerRequest1{/* values here */})
```

### StockScreenerRequest2

```go
stockScreenerRequestUnion := components.CreateStockScreenerRequestUnionStockScreenerRequest2(components.StockScreenerRequest2{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch stockScreenerRequestUnion.Type {
	case components.StockScreenerRequestUnionTypeStockScreenerRequest1:
		// stockScreenerRequestUnion.StockScreenerRequest1 is populated
	case components.StockScreenerRequestUnionTypeStockScreenerRequest2:
		// stockScreenerRequestUnion.StockScreenerRequest2 is populated
}
```
