# PredOrdersPlaceOrderRequestOutcome

The binary outcome the order trades. It is never inferred from `side`.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.PredOrdersPlaceOrderRequestOutcomeYes

// Open enum: custom values can be created with a direct type cast
custom := components.PredOrdersPlaceOrderRequestOutcome("custom_value")
```


## Values

| Name                                    | Value                                   |
| --------------------------------------- | --------------------------------------- |
| `PredOrdersPlaceOrderRequestOutcomeYes` | YES                                     |
| `PredOrdersPlaceOrderRequestOutcomeNo`  | NO                                      |