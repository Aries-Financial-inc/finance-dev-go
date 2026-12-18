# SearchData


## Supported Types

### PredMdBaseEventSearchResult

```go
searchData := operations.CreateSearchDataBaseEvents(components.PredMdBaseEventSearchResult{/* values here */})
```

### PredMdContractSearchResult

```go
searchData := operations.CreateSearchDataContracts(components.PredMdContractSearchResult{/* values here */})
```

### PredMdEventSearchResult

```go
searchData := operations.CreateSearchDataEvents(components.PredMdEventSearchResult{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch searchData.Type {
	case operations.SearchDataTypeBaseEvents:
		// searchData.PredMdBaseEventSearchResult is populated
	case operations.SearchDataTypeContracts:
		// searchData.PredMdContractSearchResult is populated
	case operations.SearchDataTypeEvents:
		// searchData.PredMdEventSearchResult is populated
	default:
		// Unknown type - use searchData.GetUnknownRaw() for raw JSON
}
```
