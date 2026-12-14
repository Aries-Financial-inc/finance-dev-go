# State

Order lifecycle state. `unknown` means order entry lost track of the order and says so rather than guessing; see `certainty`.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.StatePendingNew

// Open enum: custom values can be created with a direct type cast
custom := components.State("custom_value")
```


## Values

| Name                   | Value                  |
| ---------------------- | ---------------------- |
| `StatePendingNew`      | pending_new            |
| `StateNew`             | new                    |
| `StatePartiallyFilled` | partially_filled       |
| `StateFilled`          | filled                 |
| `StateCanceled`        | canceled               |
| `StateRejected`        | rejected               |
| `StateExpired`         | expired                |
| `StateDoneForDay`      | done_for_day           |
| `StateUnknown`         | unknown                |