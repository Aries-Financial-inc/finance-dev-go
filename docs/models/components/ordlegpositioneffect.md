# OrdLegPositionEffect

Whether this leg opens or closes a position. Use `OPEN` for a new position and `CLOSE` when closing an existing position.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.OrdLegPositionEffectO

// Open enum: custom values can be created with a direct type cast
custom := components.OrdLegPositionEffect("custom_value")
```


## Values

| Name                        | Value                       |
| --------------------------- | --------------------------- |
| `OrdLegPositionEffectO`     | O                           |
| `OrdLegPositionEffectC`     | C                           |
| `OrdLegPositionEffectOpen`  | OPEN                        |
| `OrdLegPositionEffectClose` | CLOSE                       |