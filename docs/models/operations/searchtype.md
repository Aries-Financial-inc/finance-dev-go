# SearchType

Level hits come back at. `contracts` (default) returns matching contracts; `events` returns one hit per event and `base-events` one per base event, each with its own fields, a count of matching contracts and the first contractsPerHit of them in the sortBy order. Echoed in the response.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/operations"
)

value := operations.SearchTypeContracts

// Open enum: custom values can be created with a direct type cast
custom := operations.SearchType("custom_value")
```


## Values

| Name                   | Value                  |
| ---------------------- | ---------------------- |
| `SearchTypeContracts`  | contracts              |
| `SearchTypeEvents`     | events                 |
| `SearchTypeBaseEvents` | base-events            |