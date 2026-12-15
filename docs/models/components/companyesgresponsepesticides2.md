# CompanyEsgResponsePesticides2

Whether the company has pesticides-related involvement.


## Supported Types

### 

```go
companyEsgResponsePesticides2 := components.CreateCompanyEsgResponsePesticides2Boolean(bool{/* values here */})
```

### CompanyEsgResponsePesticides1

```go
companyEsgResponsePesticides2 := components.CreateCompanyEsgResponsePesticides2CompanyEsgResponsePesticides1(components.CompanyEsgResponsePesticides1{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch companyEsgResponsePesticides2.Type {
	case components.CompanyEsgResponsePesticides2TypeBoolean:
		// companyEsgResponsePesticides2.Boolean is populated
	case components.CompanyEsgResponsePesticides2TypeCompanyEsgResponsePesticides1:
		// companyEsgResponsePesticides2.CompanyEsgResponsePesticides1 is populated
	default:
		// Unknown type - use companyEsgResponsePesticides2.GetUnknownRaw() for raw JSON
}
```
