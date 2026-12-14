# TradeOrderLegV2PutCall

Option contract type. CALL gives the right to buy; PUT gives the right to sell.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.TradeOrderLegV2PutCallCall

// Open enum: custom values can be created with a direct type cast
custom := components.TradeOrderLegV2PutCall("custom_value")
```


## Values

| Name                         | Value                        |
| ---------------------------- | ---------------------------- |
| `TradeOrderLegV2PutCallCall` | CALL                         |
| `TradeOrderLegV2PutCallPut`  | PUT                          |