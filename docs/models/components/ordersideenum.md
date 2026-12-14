# OrderSideEnum

Which direction to trade in. Pick one:
- `BUY` — buying shares or contracts (opens a long position or closes an existing short).
- `SELL` — selling shares or contracts you already hold (closes a long position).
- `SELL_SHORT` — selling shares you do not own (opens a short position). Subject to short-sale regulations.
- `BUY_TO_COVER` — buying shares to close an open short position.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.OrderSideEnumBuy

// Open enum: custom values can be created with a direct type cast
custom := components.OrderSideEnum("custom_value")
```


## Values

| Name                      | Value                     |
| ------------------------- | ------------------------- |
| `OrderSideEnumBuy`        | BUY                       |
| `OrderSideEnumSell`       | SELL                      |
| `OrderSideEnumSellShort`  | SELL_SHORT                |
| `OrderSideEnumBuyToCover` | BUY_TO_COVER              |