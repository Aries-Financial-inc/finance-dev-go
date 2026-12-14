# GetOptionTradesOrder

Sort direction for results. Use ascending for oldest or smallest first, descending for newest or largest first.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/operations"
)

value := operations.GetOptionTradesOrderAsc

// Open enum: custom values can be created with a direct type cast
custom := operations.GetOptionTradesOrder("custom_value")
```


## Values

| Name                       | Value                      |
| -------------------------- | -------------------------- |
| `GetOptionTradesOrderAsc`  | asc                        |
| `GetOptionTradesOrderDesc` | desc                       |