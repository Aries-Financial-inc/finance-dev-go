# ContractState

`ACTIVE` while it trades, `CLOSED` once trading has ended and the result is not yet known, `SETTLED` once it is, and `DELETED` if the venue withdrew it. `CLOSED` and `SETTLED` are never left.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.ContractStateActive

// Open enum: custom values can be created with a direct type cast
custom := components.ContractState("custom_value")
```


## Values

| Name                   | Value                  |
| ---------------------- | ---------------------- |
| `ContractStateActive`  | ACTIVE                 |
| `ContractStateClosed`  | CLOSED                 |
| `ContractStateSettled` | SETTLED                |
| `ContractStateDeleted` | DELETED                |