# TradeOrderLegV2Side

Direction for this leg. BUY purchases the instrument; SELL sells it.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.TradeOrderLegV2SideBuy

// Open enum: custom values can be created with a direct type cast
custom := components.TradeOrderLegV2Side("custom_value")
```


## Values

| Name                      | Value                     |
| ------------------------- | ------------------------- |
| `TradeOrderLegV2SideBuy`  | BUY                       |
| `TradeOrderLegV2SideSell` | SELL                      |