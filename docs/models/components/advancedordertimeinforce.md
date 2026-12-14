# AdvancedOrderTimeInForce

Option orders accept only `DAY` and `GTC`.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.AdvancedOrderTimeInForceDay

// Open enum: custom values can be created with a direct type cast
custom := components.AdvancedOrderTimeInForce("custom_value")
```


## Values

| Name                                    | Value                                   |
| --------------------------------------- | --------------------------------------- |
| `AdvancedOrderTimeInForceDay`           | DAY                                     |
| `AdvancedOrderTimeInForceGtc`           | GTC                                     |
| `AdvancedOrderTimeInForceIoc`           | IOC                                     |
| `AdvancedOrderTimeInForceFok`           | FOK                                     |
| `AdvancedOrderTimeInForceExtendedHours` | EXTENDED_HOURS                          |
| `AdvancedOrderTimeInForceAtTheOpening`  | AT_THE_OPENING                          |
| `AdvancedOrderTimeInForceAtTheClose`    | AT_THE_CLOSE                            |
| `AdvancedOrderTimeInForceAto`           | ATO                                     |
| `AdvancedOrderTimeInForceAtc`           | ATC                                     |
| `AdvancedOrderTimeInForceExt`           | EXT                                     |