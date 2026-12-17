# NotFound

404 responses may use a flat or nested error shape.


## Supported Types

### ErrorResponse

```go
notFound := apierrors.CreateNotFoundErrorResponse(apierrors.ErrorResponse{/* values here */})
```

### AuthenticationErrorEnvelope

```go
notFound := apierrors.CreateNotFoundAuthenticationErrorEnvelope(apierrors.AuthenticationErrorEnvelope{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch notFound.Type {
	case apierrors.NotFoundTypeErrorResponse:
		// notFound.ErrorResponse is populated
	case apierrors.NotFoundTypeAuthenticationErrorEnvelope:
		// notFound.AuthenticationErrorEnvelope is populated
	default:
		// Unknown type - use notFound.GetUnknownRaw() for raw JSON
}
```
