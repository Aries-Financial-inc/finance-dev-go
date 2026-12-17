# HistoricalEsgResponseAntitrust

Antitrust-related disclosure for the company: a flag or free text.


## Supported Types

### 

```go
historicalEsgResponseAntitrust := components.CreateHistoricalEsgResponseAntitrustBoolean(bool{/* values here */})
```

### 

```go
historicalEsgResponseAntitrust := components.CreateHistoricalEsgResponseAntitrustStr(string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch historicalEsgResponseAntitrust.Type {
	case components.HistoricalEsgResponseAntitrustTypeBoolean:
		// historicalEsgResponseAntitrust.Boolean is populated
	case components.HistoricalEsgResponseAntitrustTypeStr:
		// historicalEsgResponseAntitrust.Str is populated
	default:
		// Unknown type - use historicalEsgResponseAntitrust.GetUnknownRaw() for raw JSON
}
```
