# CancelOrdRequestPutCall2

Option contract type for option cancels. Use `CALL` for calls and `PUT` for puts. Omit for equity cancels.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.CancelOrdRequestPutCall2Put

// Open enum: custom values can be created with a direct type cast
custom := components.CancelOrdRequestPutCall2("custom_value")
```


## Values

| Name                           | Value                          |
| ------------------------------ | ------------------------------ |
| `CancelOrdRequestPutCall2Put`  | PUT                            |
| `CancelOrdRequestPutCall2Call` | CALL                           |
| `CancelOrdRequestPutCall2P`    | P                              |
| `CancelOrdRequestPutCall2C`    | C                              |