# HistoricalEsgResponseCarbonReductionPolicy

Whether the company has a carbon reduction policy: a flag or free text.


## Supported Types

### 

```go
historicalEsgResponseCarbonReductionPolicy := components.CreateHistoricalEsgResponseCarbonReductionPolicyBoolean(bool{/* values here */})
```

### 

```go
historicalEsgResponseCarbonReductionPolicy := components.CreateHistoricalEsgResponseCarbonReductionPolicyStr(string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch historicalEsgResponseCarbonReductionPolicy.Type {
	case components.HistoricalEsgResponseCarbonReductionPolicyTypeBoolean:
		// historicalEsgResponseCarbonReductionPolicy.Boolean is populated
	case components.HistoricalEsgResponseCarbonReductionPolicyTypeStr:
		// historicalEsgResponseCarbonReductionPolicy.Str is populated
	default:
		// Unknown type - use historicalEsgResponseCarbonReductionPolicy.GetUnknownRaw() for raw JSON
}
```
