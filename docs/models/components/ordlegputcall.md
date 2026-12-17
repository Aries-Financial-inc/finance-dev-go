# OrdLegPutCall

Option contract type. Use `CALL` for call options and `PUT` for put options.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.OrdLegPutCallPut

// Open enum: custom values can be created with a direct type cast
custom := components.OrdLegPutCall("custom_value")
```


## Values

| Name                | Value               |
| ------------------- | ------------------- |
| `OrdLegPutCallPut`  | PUT                 |
| `OrdLegPutCallCall` | CALL                |
| `OrdLegPutCallP`    | P                   |
| `OrdLegPutCallC`    | C                   |