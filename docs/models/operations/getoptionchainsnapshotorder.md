# GetOptionChainSnapshotOrder

Sort direction for results. Use ascending for oldest or smallest first, descending for newest or largest first.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/operations"
)

value := operations.GetOptionChainSnapshotOrderAsc

// Open enum: custom values can be created with a direct type cast
custom := operations.GetOptionChainSnapshotOrder("custom_value")
```


## Values

| Name                              | Value                             |
| --------------------------------- | --------------------------------- |
| `GetOptionChainSnapshotOrderAsc`  | asc                               |
| `GetOptionChainSnapshotOrderDesc` | desc                              |