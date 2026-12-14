# TradeOrderLegV2PositionEffect

Whether this leg opens a new position or closes an existing one:
- `OPEN` — opens a new position (or increases an existing one).
- `CLOSE` — closes an existing position (or reduces it).

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.TradeOrderLegV2PositionEffectOpen

// Open enum: custom values can be created with a direct type cast
custom := components.TradeOrderLegV2PositionEffect("custom_value")
```


## Values

| Name                                 | Value                                |
| ------------------------------------ | ------------------------------------ |
| `TradeOrderLegV2PositionEffectOpen`  | OPEN                                 |
| `TradeOrderLegV2PositionEffectClose` | CLOSE                                |