# AdjustmentType

Type of stock split adjustment

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.AdjustmentTypeForwardSplit

// Open enum: custom values can be created with a direct type cast
custom := components.AdjustmentType("custom_value")
```


## Values

| Name                          | Value                         |
| ----------------------------- | ----------------------------- |
| `AdjustmentTypeForwardSplit`  | forward_split                 |
| `AdjustmentTypeReverseSplit`  | reverse_split                 |
| `AdjustmentTypeStockDividend` | stock_dividend                |