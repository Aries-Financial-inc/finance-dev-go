# InstrumentType

Instrument class returned by symbol search.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.InstrumentTypeStock

// Open enum: custom values can be created with a direct type cast
custom := components.InstrumentType("custom_value")
```


## Values

| Name                   | Value                  |
| ---------------------- | ---------------------- |
| `InstrumentTypeStock`  | stock                  |
| `InstrumentTypeOption` | option                 |