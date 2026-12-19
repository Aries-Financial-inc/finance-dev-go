# ReplaceOrdResponseStatus

Order status after the replace request. Typical values after a successful replace:
- `PENDING_REPLACE` — replace request accepted by the broker but not yet final. Keep monitoring; will move to `REPLACED` once confirmed.
- `REPLACED` — the modification took effect. From now on, refer to the order by the new `clOrdId`.
- `REJECTED` — the replace was refused (e.g. the order had already fully filled). The original order is unchanged.

The full FIX OrdStatus enum is supported — see the Place Order response for the complete list of possible values.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.ReplaceOrdResponseStatusNew

// Open enum: custom values can be created with a direct type cast
custom := components.ReplaceOrdResponseStatus("custom_value")
```


## Values

| Name                                      | Value                                     |
| ----------------------------------------- | ----------------------------------------- |
| `ReplaceOrdResponseStatusNew`             | NEW                                       |
| `ReplaceOrdResponseStatusPartiallyFilled` | PARTIALLY_FILLED                          |
| `ReplaceOrdResponseStatusFilled`          | FILLED                                    |
| `ReplaceOrdResponseStatusDoneForDay`      | DONE_FOR_DAY                              |
| `ReplaceOrdResponseStatusCanceled`        | CANCELED                                  |
| `ReplaceOrdResponseStatusReplaced`        | REPLACED                                  |
| `ReplaceOrdResponseStatusPendingCancel`   | PENDING_CANCEL                            |
| `ReplaceOrdResponseStatusStopped`         | STOPPED                                   |
| `ReplaceOrdResponseStatusRejected`        | REJECTED                                  |
| `ReplaceOrdResponseStatusSuspended`       | SUSPENDED                                 |
| `ReplaceOrdResponseStatusPendingNew`      | PENDING_NEW                               |
| `ReplaceOrdResponseStatusCalculated`      | CALCULATED                                |
| `ReplaceOrdResponseStatusExpired`         | EXPIRED                                   |
| `ReplaceOrdResponseStatusAcceptedForBid`  | ACCEPTED_FOR_BID                          |
| `ReplaceOrdResponseStatusPendingReplace`  | PENDING_REPLACE                           |
| `ReplaceOrdResponseStatusSuperseded`      | SUPERSEDED                                |