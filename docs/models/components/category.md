# Category

What kind of trade this order represents.
- `EQUITY` — Plain stock or ETF order.
- `SINGLE_LEG` — One option contract (call or put).
- `MULTI_LEG` — Two-to-four-leg option strategy (spread, condor, straddle, etc.). See the `legs` array.

Omitted when the order has not been classified.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.CategorySingleLeg

// Open enum: custom values can be created with a direct type cast
custom := components.Category("custom_value")
```


## Values

| Name                | Value               |
| ------------------- | ------------------- |
| `CategorySingleLeg` | SINGLE_LEG          |
| `CategoryMultiLeg`  | MULTI_LEG           |
| `CategoryEquity`    | EQUITY              |