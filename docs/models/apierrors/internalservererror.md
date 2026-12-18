# InternalServerError

5xx responses may use a flat or nested error shape.


## Supported Types

### ErrorResponse

```go
internalServerError := apierrors.CreateInternalServerErrorErrorResponse(apierrors.ErrorResponse{/* values here */})
```

### AuthenticationErrorEnvelope

```go
internalServerError := apierrors.CreateInternalServerErrorAuthenticationErrorEnvelope(apierrors.AuthenticationErrorEnvelope{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch internalServerError.Type {
	case apierrors.InternalServerErrorTypeErrorResponse:
		// internalServerError.ErrorResponse is populated
	case apierrors.InternalServerErrorTypeAuthenticationErrorEnvelope:
		// internalServerError.AuthenticationErrorEnvelope is populated
	default:
		// Unknown type - use internalServerError.GetUnknownRaw() for raw JSON
}
```
