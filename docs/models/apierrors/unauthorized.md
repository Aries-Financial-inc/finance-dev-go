# Unauthorized

401 responses may use a flat `ErrorResponse` shape or a nested `error` object. Inspect `error`: if it is a string, use the flat shape; if it is an object, use the structured shape.


## Supported Types

### ErrorResponse

```go
unauthorized := apierrors.CreateUnauthorizedErrorResponse(apierrors.ErrorResponse{/* values here */})
```

### AuthenticationErrorEnvelope

```go
unauthorized := apierrors.CreateUnauthorizedAuthenticationErrorEnvelope(apierrors.AuthenticationErrorEnvelope{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch unauthorized.Type {
	case apierrors.UnauthorizedTypeErrorResponse:
		// unauthorized.ErrorResponse is populated
	case apierrors.UnauthorizedTypeAuthenticationErrorEnvelope:
		// unauthorized.AuthenticationErrorEnvelope is populated
	default:
		// Unknown type - use unauthorized.GetUnknownRaw() for raw JSON
}
```
