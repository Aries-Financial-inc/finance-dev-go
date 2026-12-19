# OrderHistoryBadRequest

Bad request: missing or invalid `from`/`to`, range over 90 days, or invalid `order_by`, returned as a flat `ErrorResponse` (`error` string). Account-ID path validation failures return the nested error envelope.


## Supported Types

### ErrorResponse

```go
orderHistoryBadRequest := apierrors.CreateOrderHistoryBadRequestErrorResponse(apierrors.ErrorResponse{/* values here */})
```

### AuthenticationErrorEnvelope

```go
orderHistoryBadRequest := apierrors.CreateOrderHistoryBadRequestAuthenticationErrorEnvelope(apierrors.AuthenticationErrorEnvelope{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch orderHistoryBadRequest.Type {
	case apierrors.OrderHistoryBadRequestTypeErrorResponse:
		// orderHistoryBadRequest.ErrorResponse is populated
	case apierrors.OrderHistoryBadRequestTypeAuthenticationErrorEnvelope:
		// orderHistoryBadRequest.AuthenticationErrorEnvelope is populated
	default:
		// Unknown type - use orderHistoryBadRequest.GetUnknownRaw() for raw JSON
}
```
