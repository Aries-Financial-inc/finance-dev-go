# Forbidden

403 responses may use a flat or nested error shape.


## Supported Types

### ErrorResponse

```go
forbidden := apierrors.CreateForbiddenErrorResponse(apierrors.ErrorResponse{/* values here */})
```

### AuthenticationErrorEnvelope

```go
forbidden := apierrors.CreateForbiddenAuthenticationErrorEnvelope(apierrors.AuthenticationErrorEnvelope{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch forbidden.Type {
	case apierrors.ForbiddenTypeErrorResponse:
		// forbidden.ErrorResponse is populated
	case apierrors.ForbiddenTypeAuthenticationErrorEnvelope:
		// forbidden.AuthenticationErrorEnvelope is populated
	default:
		// Unknown type - use forbidden.GetUnknownRaw() for raw JSON
}
```
