# OrderBy

Sort direction by `order_created_at`. Defaults to `desc` (newest first). Use `asc` for chronological exports.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/operations"
)

value := operations.OrderByAsc

// Open enum: custom values can be created with a direct type cast
custom := operations.OrderBy("custom_value")
```


## Values

| Name          | Value         |
| ------------- | ------------- |
| `OrderByAsc`  | asc           |
| `OrderByDesc` | desc          |