# GetStockTradesOrder

Sort direction for results. Use ascending for oldest or smallest first, descending for newest or largest first.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/operations"
)

value := operations.GetStockTradesOrderAsc

// Open enum: custom values can be created with a direct type cast
custom := operations.GetStockTradesOrder("custom_value")
```


## Values

| Name                      | Value                     |
| ------------------------- | ------------------------- |
| `GetStockTradesOrderAsc`  | asc                       |
| `GetStockTradesOrderDesc` | desc                      |