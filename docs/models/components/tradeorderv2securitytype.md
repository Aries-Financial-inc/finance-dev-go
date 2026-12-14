# TradeOrderV2SecurityType

Instrument type for the order. EQUITY is stock or ETF; OPTION is an options contract.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.TradeOrderV2SecurityTypeEquity

// Open enum: custom values can be created with a direct type cast
custom := components.TradeOrderV2SecurityType("custom_value")
```


## Values

| Name                             | Value                            |
| -------------------------------- | -------------------------------- |
| `TradeOrderV2SecurityTypeEquity` | EQUITY                           |
| `TradeOrderV2SecurityTypeOption` | OPTION                           |