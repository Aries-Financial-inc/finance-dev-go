# CancelOrdResponseStatus

Order status after the cancel request. Typical values after a successful cancel:
- `PENDING_CANCEL` — cancel request accepted by the broker but not yet final. Keep monitoring; will move to `CANCELED` once confirmed.
- `CANCELED` — order is fully cancelled; no further fills will occur.
- `REJECTED` — the cancel was refused (e.g. the order had already fully filled). The original order is unchanged.

The full FIX OrdStatus enum is supported — see the Place Order response for the complete list of possible values.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.CancelOrdResponseStatusNew

// Open enum: custom values can be created with a direct type cast
custom := components.CancelOrdResponseStatus("custom_value")
```


## Values

| Name                                     | Value                                    |
| ---------------------------------------- | ---------------------------------------- |
| `CancelOrdResponseStatusNew`             | NEW                                      |
| `CancelOrdResponseStatusPartiallyFilled` | PARTIALLY_FILLED                         |
| `CancelOrdResponseStatusFilled`          | FILLED                                   |
| `CancelOrdResponseStatusDoneForDay`      | DONE_FOR_DAY                             |
| `CancelOrdResponseStatusCanceled`        | CANCELED                                 |
| `CancelOrdResponseStatusReplaced`        | REPLACED                                 |
| `CancelOrdResponseStatusPendingCancel`   | PENDING_CANCEL                           |
| `CancelOrdResponseStatusStopped`         | STOPPED                                  |
| `CancelOrdResponseStatusRejected`        | REJECTED                                 |
| `CancelOrdResponseStatusSuspended`       | SUSPENDED                                |
| `CancelOrdResponseStatusPendingNew`      | PENDING_NEW                              |
| `CancelOrdResponseStatusCalculated`      | CALCULATED                               |
| `CancelOrdResponseStatusExpired`         | EXPIRED                                  |
| `CancelOrdResponseStatusAcceptedForBid`  | ACCEPTED_FOR_BID                         |
| `CancelOrdResponseStatusPendingReplace`  | PENDING_REPLACE                          |
| `CancelOrdResponseStatusSuperseded`      | SUPERSEDED                               |