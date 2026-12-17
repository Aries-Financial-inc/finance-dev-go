# AdvancedOrderRole

The order's role within its advanced-order list.
- `SIBLING` — An OCO order.
- `ENTRY`, `PROFIT_TARGET`, `STOP_LOSS` — Bracket orders.
- `PARENT`, `CHILD` — OTO and OTOCO orders.

Omitted for ordinary orders.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.AdvancedOrderRoleSibling

// Open enum: custom values can be created with a direct type cast
custom := components.AdvancedOrderRole("custom_value")
```


## Values

| Name                            | Value                           |
| ------------------------------- | ------------------------------- |
| `AdvancedOrderRoleSibling`      | SIBLING                         |
| `AdvancedOrderRoleEntry`        | ENTRY                           |
| `AdvancedOrderRoleProfitTarget` | PROFIT_TARGET                   |
| `AdvancedOrderRoleStopLoss`     | STOP_LOSS                       |
| `AdvancedOrderRoleParent`       | PARENT                          |
| `AdvancedOrderRoleChild`        | CHILD                           |