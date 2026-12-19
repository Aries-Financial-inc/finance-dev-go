# HistoricalEsgResponsePesticides1


## Supported Types

### 

```go
historicalEsgResponsePesticides1 := components.CreateHistoricalEsgResponsePesticides1Str(string{/* values here */})
```

### 

```go
historicalEsgResponsePesticides1 := components.CreateHistoricalEsgResponsePesticides1Boolean(bool{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch historicalEsgResponsePesticides1.Type {
	case components.HistoricalEsgResponsePesticides1TypeStr:
		// historicalEsgResponsePesticides1.Str is populated
	case components.HistoricalEsgResponsePesticides1TypeBoolean:
		// historicalEsgResponsePesticides1.Boolean is populated
	default:
		// Unknown type - use historicalEsgResponsePesticides1.GetUnknownRaw() for raw JSON
}
```
