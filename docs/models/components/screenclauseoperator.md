# ScreenClauseOperator

Comparison: eq, gt, gte, lt, lte, contains

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.ScreenClauseOperatorEq

// Open enum: custom values can be created with a direct type cast
custom := components.ScreenClauseOperator("custom_value")
```


## Values

| Name                           | Value                          |
| ------------------------------ | ------------------------------ |
| `ScreenClauseOperatorEq`       | eq                             |
| `ScreenClauseOperatorGt`       | gt                             |
| `ScreenClauseOperatorGte`      | gte                            |
| `ScreenClauseOperatorLt`       | lt                             |
| `ScreenClauseOperatorLte`      | lte                            |
| `ScreenClauseOperatorContains` | contains                       |