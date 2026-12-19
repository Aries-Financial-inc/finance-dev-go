# CompanyEsgResponseCarbonReductionPolicy

Whether the company has a carbon reduction policy: a flag or free text.


## Supported Types

### 

```go
companyEsgResponseCarbonReductionPolicy := components.CreateCompanyEsgResponseCarbonReductionPolicyBoolean(bool{/* values here */})
```

### 

```go
companyEsgResponseCarbonReductionPolicy := components.CreateCompanyEsgResponseCarbonReductionPolicyStr(string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch companyEsgResponseCarbonReductionPolicy.Type {
	case components.CompanyEsgResponseCarbonReductionPolicyTypeBoolean:
		// companyEsgResponseCarbonReductionPolicy.Boolean is populated
	case components.CompanyEsgResponseCarbonReductionPolicyTypeStr:
		// companyEsgResponseCarbonReductionPolicy.Str is populated
	default:
		// Unknown type - use companyEsgResponseCarbonReductionPolicy.GetUnknownRaw() for raw JSON
}
```
