# OrderType

ForecastEx does not support `stop` or `market_to_limit` orders.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.OrderTypeLimit

// Open enum: custom values can be created with a direct type cast
custom := components.OrderType("custom_value")
```


## Values

| Name                 | Value                |
| -------------------- | -------------------- |
| `OrderTypeLimit`     | limit                |
| `OrderTypeStopLimit` | stop_limit           |