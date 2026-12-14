# AdvancedOrderType

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.AdvancedOrderTypeMarket

// Open enum: custom values can be created with a direct type cast
custom := components.AdvancedOrderType("custom_value")
```


## Values

| Name                         | Value                        |
| ---------------------------- | ---------------------------- |
| `AdvancedOrderTypeMarket`    | MARKET                       |
| `AdvancedOrderTypeLimit`     | LIMIT                        |
| `AdvancedOrderTypeStop`      | STOP                         |
| `AdvancedOrderTypeStopLimit` | STOP_LIMIT                   |