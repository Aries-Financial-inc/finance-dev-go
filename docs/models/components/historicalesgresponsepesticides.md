# HistoricalEsgResponsePesticides

Pesticides-related disclosure for the company: a flag or free text.


## Supported Types

### 

```go
historicalEsgResponsePesticides := components.CreateHistoricalEsgResponsePesticidesBoolean(bool{/* values here */})
```

### 

```go
historicalEsgResponsePesticides := components.CreateHistoricalEsgResponsePesticidesStr(string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch historicalEsgResponsePesticides.Type {
	case components.HistoricalEsgResponsePesticidesTypeBoolean:
		// historicalEsgResponsePesticides.Boolean is populated
	case components.HistoricalEsgResponsePesticidesTypeStr:
		// historicalEsgResponsePesticides.Str is populated
	default:
		// Unknown type - use historicalEsgResponsePesticides.GetUnknownRaw() for raw JSON
}
```
