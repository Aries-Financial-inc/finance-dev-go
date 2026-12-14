# AdvancedOrderSecurityType

Defaults to `OPT` for an OSI symbol and `CS` otherwise.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.AdvancedOrderSecurityTypeCs

// Open enum: custom values can be created with a direct type cast
custom := components.AdvancedOrderSecurityType("custom_value")
```


## Values

| Name                           | Value                          |
| ------------------------------ | ------------------------------ |
| `AdvancedOrderSecurityTypeCs`  | CS                             |
| `AdvancedOrderSecurityTypeOpt` | OPT                            |