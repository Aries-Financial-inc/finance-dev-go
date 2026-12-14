# AdjustmentType

Exact type: forward_split, reverse_split, stock_dividend

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/operations"
)

value := operations.AdjustmentTypeForwardSplit

// Open enum: custom values can be created with a direct type cast
custom := operations.AdjustmentType("custom_value")
```


## Values

| Name                          | Value                         |
| ----------------------------- | ----------------------------- |
| `AdjustmentTypeForwardSplit`  | forward_split                 |
| `AdjustmentTypeReverseSplit`  | reverse_split                 |
| `AdjustmentTypeStockDividend` | stock_dividend                |