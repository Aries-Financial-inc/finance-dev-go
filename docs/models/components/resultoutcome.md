# ResultOutcome

The winning outcome, when `settlementValue` is `1` or `0`. Only when `SETTLED`.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.ResultOutcomeYes

// Open enum: custom values can be created with a direct type cast
custom := components.ResultOutcome("custom_value")
```


## Values

| Name               | Value              |
| ------------------ | ------------------ |
| `ResultOutcomeYes` | YES                |
| `ResultOutcomeNo`  | NO                 |