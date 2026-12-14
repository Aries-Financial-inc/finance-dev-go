# SecurityTypeEnum

What kind of instrument the order is for. Pick one:
- `CS` — Common Stock (equity / ETF).
- `OPT` — Option contract (call or put).

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.SecurityTypeEnumCs

// Open enum: custom values can be created with a direct type cast
custom := components.SecurityTypeEnum("custom_value")
```


## Values

| Name                  | Value                 |
| --------------------- | --------------------- |
| `SecurityTypeEnumCs`  | CS                    |
| `SecurityTypeEnumOpt` | OPT                   |