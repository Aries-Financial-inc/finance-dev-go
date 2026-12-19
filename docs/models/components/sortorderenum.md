# SortOrderEnum

Sort direction for results. Use ascending for oldest or smallest first, descending for newest or largest first.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.SortOrderEnumAsc

// Open enum: custom values can be created with a direct type cast
custom := components.SortOrderEnum("custom_value")
```


## Values

| Name                | Value               |
| ------------------- | ------------------- |
| `SortOrderEnumAsc`  | asc                 |
| `SortOrderEnumDesc` | desc                |