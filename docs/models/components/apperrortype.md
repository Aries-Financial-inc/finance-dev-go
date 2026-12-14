# AppErrorType

Categorical error type. Use this for branching error-handling logic; the values are stable across endpoints:
- `VALIDATION` — request body or query parameters failed validation.
- `AUTHENTICATION` — missing, invalid, or expired token.
- `AUTHORIZATION` — token is valid but lacks the required scope/permission.
- `NOT_FOUND` — the requested resource does not exist.
- `CONFLICT` — request conflicts with current state (e.g. duplicate).
- `INTERNAL` — server-side error; retry or contact support.
- `TIMEOUT` — operation took too long.
- `UNKNOWN` — uncategorized error; check `message`.
(Additional categorical values may appear in service-specific responses.)

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.AppErrorTypeUnknown

// Open enum: custom values can be created with a direct type cast
custom := components.AppErrorType("custom_value")
```


## Values

| Name                             | Value                            |
| -------------------------------- | -------------------------------- |
| `AppErrorTypeUnknown`            | UNKNOWN                          |
| `AppErrorTypeValidation`         | VALIDATION                       |
| `AppErrorTypeAuthentication`     | AUTHENTICATION                   |
| `AppErrorTypeAuthorization`      | AUTHORIZATION                    |
| `AppErrorTypeNotFound`           | NOT_FOUND                        |
| `AppErrorTypeConflict`           | CONFLICT                         |
| `AppErrorTypeInternal`           | INTERNAL                         |
| `AppErrorTypeTimeout`            | TIMEOUT                          |
| `AppErrorTypeRateLimit`          | RATE_LIMIT                       |
| `AppErrorTypeBadRequest`         | BAD_REQUEST                      |
| `AppErrorTypeDatabase`           | DATABASE                         |
| `AppErrorTypeExternalService`    | EXTERNAL_SERVICE                 |
| `AppErrorTypePreconditionFailed` | PRECONDITION_FAILED              |
| `AppErrorTypeServiceUnavailable` | SERVICE_UNAVAILABLE              |
| `AppErrorTypeGrpc`               | GRPC                             |
| `AppErrorTypeQueue`              | QUEUE                            |
| `AppErrorTypeJSONParsing`        | JSON_PARSING                     |