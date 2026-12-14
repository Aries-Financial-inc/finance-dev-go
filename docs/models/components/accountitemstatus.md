# AccountItemStatus

Account status. **OPEN** = account open for trading; **SUSPENDED** = account suspended; **CLOSED** = account closed; **PENDING_APEX_VERIFICATION** = sent to Apex, awaiting verification; **CANCELED** = account canceled; **REJECTED** = application/account rejected.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.AccountItemStatusNew

// Open enum: custom values can be created with a direct type cast
custom := components.AccountItemStatus("custom_value")
```


## Values

| Name                                        | Value                                       |
| ------------------------------------------- | ------------------------------------------- |
| `AccountItemStatusNew`                      | NEW                                         |
| `AccountItemStatusPendingPlaidVerification` | PENDING_PLAID_VERIFICATION                  |
| `AccountItemStatusPendingApexVerification`  | PENDING_APEX_VERIFICATION                   |
| `AccountItemStatusReadyForBackOffice`       | READY_FOR_BACK_OFFICE                       |
| `AccountItemStatusBackOffice`               | BACK_OFFICE                                 |
| `AccountItemStatusOpen`                     | OPEN                                        |
| `AccountItemStatusCanceled`                 | CANCELED                                    |
| `AccountItemStatusRejected`                 | REJECTED                                    |
| `AccountItemStatusSuspended`                | SUSPENDED                                   |
| `AccountItemStatusClosed`                   | CLOSED                                      |
| `AccountItemStatusError`                    | ERROR                                       |
| `AccountItemStatusAwaitingReview`           | AWAITING_REVIEW                             |
| `AccountItemStatusAwaitingApex`             | AWAITING_APEX                               |
| `AccountItemStatusReturnedApex`             | RETURNED_APEX                               |
| `AccountItemStatusPendingClose`             | PENDING_CLOSE                               |
| `AccountItemStatusSterlingPending`          | STERLING_PENDING                            |