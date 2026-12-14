# CompanyEsgResponsePesticides

Pesticides-related disclosure for the company: a flag or free text.


## Supported Types

### 

```go
companyEsgResponsePesticides := components.CreateCompanyEsgResponsePesticidesBoolean(bool{/* values here */})
```

### 

```go
companyEsgResponsePesticides := components.CreateCompanyEsgResponsePesticidesStr(string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch companyEsgResponsePesticides.Type {
	case components.CompanyEsgResponsePesticidesTypeBoolean:
		// companyEsgResponsePesticides.Boolean is populated
	case components.CompanyEsgResponsePesticidesTypeStr:
		// companyEsgResponsePesticides.Str is populated
	default:
		// Unknown type - use companyEsgResponsePesticides.GetUnknownRaw() for raw JSON
}
```
