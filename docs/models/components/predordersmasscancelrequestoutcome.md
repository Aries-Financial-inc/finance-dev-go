# PredOrdersMassCancelRequestOutcome

Cancel only this outcome's orders. Requires `symbol`.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.PredOrdersMassCancelRequestOutcomeYes

// Open enum: custom values can be created with a direct type cast
custom := components.PredOrdersMassCancelRequestOutcome("custom_value")
```


## Values

| Name                                    | Value                                   |
| --------------------------------------- | --------------------------------------- |
| `PredOrdersMassCancelRequestOutcomeYes` | YES                                     |
| `PredOrdersMassCancelRequestOutcomeNo`  | NO                                      |