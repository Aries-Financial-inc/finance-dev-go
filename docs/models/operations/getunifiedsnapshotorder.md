# GetUnifiedSnapshotOrder

Sort direction for results. Use ascending for oldest or smallest first, descending for newest or largest first.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/operations"
)

value := operations.GetUnifiedSnapshotOrderAsc

// Open enum: custom values can be created with a direct type cast
custom := operations.GetUnifiedSnapshotOrder("custom_value")
```


## Values

| Name                          | Value                         |
| ----------------------------- | ----------------------------- |
| `GetUnifiedSnapshotOrderAsc`  | asc                           |
| `GetUnifiedSnapshotOrderDesc` | desc                          |