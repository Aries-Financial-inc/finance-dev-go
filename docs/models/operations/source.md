# Source

Data source. Values are case-insensitive.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/operations"
)

value := operations.SourceRealtime

// Open enum: custom values can be created with a direct type cast
custom := operations.Source("custom_value")
```


## Values

| Name             | Value            |
| ---------------- | ---------------- |
| `SourceRealtime` | realtime         |
| `SourceDelayed`  | delayed          |