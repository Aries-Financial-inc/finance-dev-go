# CompanyEsgResponseAntitrust

Antitrust-related disclosure for the company: a flag or free text.


## Supported Types

### 

```go
companyEsgResponseAntitrust := components.CreateCompanyEsgResponseAntitrustBoolean(bool{/* values here */})
```

### 

```go
companyEsgResponseAntitrust := components.CreateCompanyEsgResponseAntitrustStr(string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch companyEsgResponseAntitrust.Type {
	case components.CompanyEsgResponseAntitrustTypeBoolean:
		// companyEsgResponseAntitrust.Boolean is populated
	case components.CompanyEsgResponseAntitrustTypeStr:
		// companyEsgResponseAntitrust.Str is populated
	default:
		// Unknown type - use companyEsgResponseAntitrust.GetUnknownRaw() for raw JSON
}
```
