# HeldBy

Party of the incumbent when the incumbent is running, even after losing a primary. `null` for an open seat.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.HeldByD

// Open enum: custom values can be created with a direct type cast
custom := components.HeldBy("custom_value")
```


## Values

| Name      | Value     |
| --------- | --------- |
| `HeldByD` | D         |
| `HeldByR` | R         |
| `HeldByI` | I         |
| `HeldByO` | O         |