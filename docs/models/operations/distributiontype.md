# DistributionType

Exact type: recurring, special, supplemental, irregular, unknown

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/operations"
)

value := operations.DistributionTypeRecurring

// Open enum: custom values can be created with a direct type cast
custom := operations.DistributionType("custom_value")
```


## Values

| Name                           | Value                          |
| ------------------------------ | ------------------------------ |
| `DistributionTypeRecurring`    | recurring                      |
| `DistributionTypeSpecial`      | special                        |
| `DistributionTypeSupplemental` | supplemental                   |
| `DistributionTypeIrregular`    | irregular                      |
| `DistributionTypeUnknown`      | unknown                        |