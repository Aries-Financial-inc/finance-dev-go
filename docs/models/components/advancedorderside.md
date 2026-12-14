# AdvancedOrderSide

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.AdvancedOrderSideBuy

// Open enum: custom values can be created with a direct type cast
custom := components.AdvancedOrderSide("custom_value")
```


## Values

| Name                          | Value                         |
| ----------------------------- | ----------------------------- |
| `AdvancedOrderSideBuy`        | BUY                           |
| `AdvancedOrderSideSell`       | SELL                          |
| `AdvancedOrderSideSellShort`  | SELL_SHORT                    |
| `AdvancedOrderSideBuyToCover` | BUY_TO_COVER                  |