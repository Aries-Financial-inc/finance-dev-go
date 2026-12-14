# TechnicalIndicatorType

Technical indicator slug (e.g. `sma`, `ema`, `rsi`, `macd`, `bbands`). Pass this with the indicator endpoint to compute that indicator over the requested bars.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.TechnicalIndicatorTypeSma

// Open enum: custom values can be created with a direct type cast
custom := components.TechnicalIndicatorType("custom_value")
```


## Values

| Name                           | Value                          |
| ------------------------------ | ------------------------------ |
| `TechnicalIndicatorTypeSma`    | sma                            |
| `TechnicalIndicatorTypeEma`    | ema                            |
| `TechnicalIndicatorTypeRsi`    | rsi                            |
| `TechnicalIndicatorTypeMacd`   | macd                           |
| `TechnicalIndicatorTypeBbands` | bbands                         |
| `TechnicalIndicatorTypeStoch`  | stoch                          |
| `TechnicalIndicatorTypeAdx`    | adx                            |
| `TechnicalIndicatorTypeCci`    | cci                            |
| `TechnicalIndicatorTypeWillr`  | willr                          |
| `TechnicalIndicatorTypeMfi`    | mfi                            |