# OrdResponseStatus

Current order lifecycle state, mirroring FIX Tag 39 (OrdStatus). Most common values you'll see:
- `PENDING_NEW` — broker has not yet acknowledged the order.
- `NEW` — order is live on the exchange (working, not yet executing).
- `PARTIALLY_FILLED` — some of `qty` has filled; check `cumQty` and `leavesQty`.
- `FILLED` — the entire order has executed.
- `PENDING_CANCEL` / `CANCELED` — cancel request in progress / completed.
- `PENDING_REPLACE` / `REPLACED` — replace request in progress / completed.
- `REJECTED` — broker refused the order; see `ordRejReason` and `text`.
- `EXPIRED` — order reached its time-in-force limit without filling.
- `STOPPED`, `SUSPENDED`, `DONE_FOR_DAY`, `CALCULATED`, `ACCEPTED_FOR_BID`, `SUPERSEDED` — additional FIX states; rare in normal flows.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.OrdResponseStatusNew

// Open enum: custom values can be created with a direct type cast
custom := components.OrdResponseStatus("custom_value")
```


## Values

| Name                               | Value                              |
| ---------------------------------- | ---------------------------------- |
| `OrdResponseStatusNew`             | NEW                                |
| `OrdResponseStatusPartiallyFilled` | PARTIALLY_FILLED                   |
| `OrdResponseStatusFilled`          | FILLED                             |
| `OrdResponseStatusDoneForDay`      | DONE_FOR_DAY                       |
| `OrdResponseStatusCanceled`        | CANCELED                           |
| `OrdResponseStatusReplaced`        | REPLACED                           |
| `OrdResponseStatusPendingCancel`   | PENDING_CANCEL                     |
| `OrdResponseStatusStopped`         | STOPPED                            |
| `OrdResponseStatusRejected`        | REJECTED                           |
| `OrdResponseStatusSuspended`       | SUSPENDED                          |
| `OrdResponseStatusPendingNew`      | PENDING_NEW                        |
| `OrdResponseStatusCalculated`      | CALCULATED                         |
| `OrdResponseStatusExpired`         | EXPIRED                            |
| `OrdResponseStatusAcceptedForBid`  | ACCEPTED_FOR_BID                   |
| `OrdResponseStatusPendingReplace`  | PENDING_REPLACE                    |
| `OrdResponseStatusSuperseded`      | SUPERSEDED                         |