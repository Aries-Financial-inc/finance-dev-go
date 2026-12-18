# BadRequest

400 responses commonly use a nested `error` object (`type`, `code`, `message`, optional `details`). Some services still return flat `ErrorResponse` (`error` string, optional `codes`).


## Supported Types

### AuthenticationErrorEnvelope

```go
badRequest := apierrors.CreateBadRequestAuthenticationErrorEnvelope(apierrors.AuthenticationErrorEnvelope{/* values here */})
```

### ErrorResponse

```go
badRequest := apierrors.CreateBadRequestErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch badRequest.Type {
	case apierrors.BadRequestTypeAuthenticationErrorEnvelope:
		// badRequest.AuthenticationErrorEnvelope is populated
	case apierrors.BadRequestTypeErrorResponse:
		// badRequest.ErrorResponse is populated
	default:
		// Unknown type - use badRequest.GetUnknownRaw() for raw JSON
}
```
