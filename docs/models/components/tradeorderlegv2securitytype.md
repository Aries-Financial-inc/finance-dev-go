# TradeOrderLegV2SecurityType

Instrument type for this leg. EQUITY is stock or ETF; OPTION is an options contract.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.TradeOrderLegV2SecurityTypeEquity

// Open enum: custom values can be created with a direct type cast
custom := components.TradeOrderLegV2SecurityType("custom_value")
```


## Values

| Name                                | Value                               |
| ----------------------------------- | ----------------------------------- |
| `TradeOrderLegV2SecurityTypeEquity` | EQUITY                              |
| `TradeOrderLegV2SecurityTypeOption` | OPTION                              |