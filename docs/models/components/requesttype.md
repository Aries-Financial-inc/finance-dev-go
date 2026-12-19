# RequestType

`all` when no `symbol` was given, otherwise `by_security`.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.RequestTypeAll

// Open enum: custom values can be created with a direct type cast
custom := components.RequestType("custom_value")
```


## Values

| Name                    | Value                   |
| ----------------------- | ----------------------- |
| `RequestTypeAll`        | all                     |
| `RequestTypeBySecurity` | by_security             |