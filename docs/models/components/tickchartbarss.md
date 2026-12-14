# TickChartBarsS

Response status. `ok` means chart arrays are usable; `no_data` means no matching trade activity was found; `error` means read `errmsg`.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.TickChartBarsSOk

// Open enum: custom values can be created with a direct type cast
custom := components.TickChartBarsS("custom_value")
```


## Values

| Name                   | Value                  |
| ---------------------- | ---------------------- |
| `TickChartBarsSOk`     | ok                     |
| `TickChartBarsSNoData` | no_data                |
| `TickChartBarsSError`  | error                  |