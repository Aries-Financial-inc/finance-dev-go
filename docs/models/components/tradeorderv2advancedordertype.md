# TradeOrderV2AdvancedOrderType

Kind of advanced-order list the order was placed in.
- `OCO` — One-cancels-other siblings.
- `BRACKET` — Entry with a profit target and/or stop loss.
- `OTO` — Parent whose fill releases its children.
- `OTOCO` — Parent whose fill releases a one-cancels-other group.

Omitted for ordinary orders.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.TradeOrderV2AdvancedOrderTypeOco

// Open enum: custom values can be created with a direct type cast
custom := components.TradeOrderV2AdvancedOrderType("custom_value")
```


## Values

| Name                                   | Value                                  |
| -------------------------------------- | -------------------------------------- |
| `TradeOrderV2AdvancedOrderTypeOco`     | OCO                                    |
| `TradeOrderV2AdvancedOrderTypeBracket` | BRACKET                                |
| `TradeOrderV2AdvancedOrderTypeOto`     | OTO                                    |
| `TradeOrderV2AdvancedOrderTypeOtoco`   | OTOCO                                  |