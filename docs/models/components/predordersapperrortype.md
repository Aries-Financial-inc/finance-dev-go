# PredOrdersAppErrorType

Categorical error type, in lowercase.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.PredOrdersAppErrorTypeBadRequest

// Open enum: custom values can be created with a direct type cast
custom := components.PredOrdersAppErrorType("custom_value")
```


## Values

| Name                                   | Value                                  |
| -------------------------------------- | -------------------------------------- |
| `PredOrdersAppErrorTypeBadRequest`     | bad_request                            |
| `PredOrdersAppErrorTypeAuthentication` | authentication                         |
| `PredOrdersAppErrorTypeNotFound`       | not_found                              |
| `PredOrdersAppErrorTypeConflict`       | conflict                               |
| `PredOrdersAppErrorTypeRateLimit`      | rate_limit                             |
| `PredOrdersAppErrorTypeUnavailable`    | unavailable                            |
| `PredOrdersAppErrorTypeTimeout`        | timeout                                |
| `PredOrdersAppErrorTypeInternal`       | internal                               |