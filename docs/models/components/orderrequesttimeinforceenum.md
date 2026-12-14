# OrderRequestTimeInForceEnum

How long the order should stay alive before automatically cancelling. Pick one:
- `DAY` — Active until the end of today's regular trading session, then cancelled if not filled. The default choice for most orders.
- `GTC` — Good 'Til Cancelled. Stays open across multiple trading days until you cancel it (the broker may cap at 60–90 days).
- `IOC` — Immediate Or Cancel. Fill whatever you can right now; cancel the rest immediately. Useful when you want partial fills but no resting order.
- `FOK` — Fill Or Kill. Fill the entire order immediately, or cancel it entirely. No partial fills allowed.
- `EXTENDED_HOURS` — Active during pre-market and after-hours trading sessions in addition to regular hours.
- `AT_THE_OPENING` — Execute at the official market open price; if it can't fill at open, it's cancelled.
- `AT_THE_CLOSE` — Execute at the official market close price; if it can't fill at close, it's cancelled.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.OrderRequestTimeInForceEnumDay

// Open enum: custom values can be created with a direct type cast
custom := components.OrderRequestTimeInForceEnum("custom_value")
```


## Values

| Name                                       | Value                                      |
| ------------------------------------------ | ------------------------------------------ |
| `OrderRequestTimeInForceEnumDay`           | DAY                                        |
| `OrderRequestTimeInForceEnumGtc`           | GTC                                        |
| `OrderRequestTimeInForceEnumIoc`           | IOC                                        |
| `OrderRequestTimeInForceEnumFok`           | FOK                                        |
| `OrderRequestTimeInForceEnumExtendedHours` | EXTENDED_HOURS                             |
| `OrderRequestTimeInForceEnumAtTheOpening`  | AT_THE_OPENING                             |
| `OrderRequestTimeInForceEnumAtTheClose`    | AT_THE_CLOSE                               |
| `OrderRequestTimeInForceEnumAto`           | ATO                                        |
| `OrderRequestTimeInForceEnumAtc`           | ATC                                        |
| `OrderRequestTimeInForceEnumExt`           | EXT                                        |