# HistoricalEsgResponsePesticides2

Whether the company has pesticides-related involvement.


## Supported Types

### 

```go
historicalEsgResponsePesticides2 := components.CreateHistoricalEsgResponsePesticides2Boolean(bool{/* values here */})
```

### HistoricalEsgResponsePesticides1

```go
historicalEsgResponsePesticides2 := components.CreateHistoricalEsgResponsePesticides2HistoricalEsgResponsePesticides1(components.HistoricalEsgResponsePesticides1{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch historicalEsgResponsePesticides2.Type {
	case components.HistoricalEsgResponsePesticides2TypeBoolean:
		// historicalEsgResponsePesticides2.Boolean is populated
	case components.HistoricalEsgResponsePesticides2TypeHistoricalEsgResponsePesticides1:
		// historicalEsgResponsePesticides2.HistoricalEsgResponsePesticides1 is populated
	default:
		// Unknown type - use historicalEsgResponsePesticides2.GetUnknownRaw() for raw JSON
}
```
