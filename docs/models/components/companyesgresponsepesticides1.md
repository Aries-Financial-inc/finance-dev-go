# CompanyEsgResponsePesticides1


## Supported Types

### 

```go
companyEsgResponsePesticides1 := components.CreateCompanyEsgResponsePesticides1Str(string{/* values here */})
```

### 

```go
companyEsgResponsePesticides1 := components.CreateCompanyEsgResponsePesticides1Boolean(bool{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch companyEsgResponsePesticides1.Type {
	case components.CompanyEsgResponsePesticides1TypeStr:
		// companyEsgResponsePesticides1.Str is populated
	case components.CompanyEsgResponsePesticides1TypeBoolean:
		// companyEsgResponsePesticides1.Boolean is populated
	default:
		// Unknown type - use companyEsgResponsePesticides1.GetUnknownRaw() for raw JSON
}
```
