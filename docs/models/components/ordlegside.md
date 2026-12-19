# OrdLegSide

Direction for this option leg. Use `BUY` when buying the leg and `SELL` when selling the leg.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.OrdLegSideB

// Open enum: custom values can be created with a direct type cast
custom := components.OrdLegSide("custom_value")
```


## Values

| Name             | Value            |
| ---------------- | ---------------- |
| `OrdLegSideB`    | B                |
| `OrdLegSideS`    | S                |
| `OrdLegSideBuy`  | BUY              |
| `OrdLegSideSell` | SELL             |