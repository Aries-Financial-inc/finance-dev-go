# ScreenGroupOperator

How the clauses inside this group are combined:
- `AND` — every clause in the group must match (logical AND).
- `OR` — at least one clause in the group must match (logical OR).
- `NOT` — negate the clause inside the group (logical NOT).

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.ScreenGroupOperatorAnd

// Open enum: custom values can be created with a direct type cast
custom := components.ScreenGroupOperator("custom_value")
```


## Values

| Name                     | Value                    |
| ------------------------ | ------------------------ |
| `ScreenGroupOperatorAnd` | AND                      |
| `ScreenGroupOperatorOr`  | OR                       |
| `ScreenGroupOperatorNot` | NOT                      |