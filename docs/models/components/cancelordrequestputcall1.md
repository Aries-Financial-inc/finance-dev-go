# CancelOrdRequestPutCall1

Option contract type for option cancels. Use `CALL` for calls and `PUT` for puts. Omit for equity cancels.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.CancelOrdRequestPutCall1Put

// Open enum: custom values can be created with a direct type cast
custom := components.CancelOrdRequestPutCall1("custom_value")
```


## Values

| Name                           | Value                          |
| ------------------------------ | ------------------------------ |
| `CancelOrdRequestPutCall1Put`  | PUT                            |
| `CancelOrdRequestPutCall1Call` | CALL                           |
| `CancelOrdRequestPutCall1P`    | P                              |
| `CancelOrdRequestPutCall1C`    | C                              |