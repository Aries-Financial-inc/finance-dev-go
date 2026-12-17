# Payload


## Supported Types

### OCOPayload

```go
payload := components.CreatePayloadOCOPayload(components.OCOPayload{/* values here */})
```

### OTOPayload

```go
payload := components.CreatePayloadOTOPayload(components.OTOPayload{/* values here */})
```

### OTOCOPayload

```go
payload := components.CreatePayloadOTOCOPayload(components.OTOCOPayload{/* values here */})
```

### BracketPayload

```go
payload := components.CreatePayloadBracketPayload(components.BracketPayload{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch payload.Type {
	case components.PayloadTypeOCOPayload:
		// payload.OCOPayload is populated
	case components.PayloadTypeOTOPayload:
		// payload.OTOPayload is populated
	case components.PayloadTypeOTOCOPayload:
		// payload.OTOCOPayload is populated
	case components.PayloadTypeBracketPayload:
		// payload.BracketPayload is populated
}
```
