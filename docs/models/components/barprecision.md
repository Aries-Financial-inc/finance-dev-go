# BarPrecision

Unit of each bar. Combine with `period` to set the exact bar size.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.BarPrecisionMinutes

// Open enum: custom values can be created with a direct type cast
custom := components.BarPrecision("custom_value")
```


## Values

| Name                  | Value                 |
| --------------------- | --------------------- |
| `BarPrecisionMinutes` | Minutes               |
| `BarPrecisionHours`   | Hours                 |