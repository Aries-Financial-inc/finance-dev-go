# AccountPositionSecurityType

Indicates whether the position is an equity/stock position or an option position. Use this value to decide which position details and actions should be shown in the UI.
- `EQUITY` — a stock or ETF position.
- `OPTION` — an option contract position.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.AccountPositionSecurityTypeEquity

// Open enum: custom values can be created with a direct type cast
custom := components.AccountPositionSecurityType("custom_value")
```


## Values

| Name                                | Value                               |
| ----------------------------------- | ----------------------------------- |
| `AccountPositionSecurityTypeEquity` | EQUITY                              |
| `AccountPositionSecurityTypeOption` | OPTION                              |