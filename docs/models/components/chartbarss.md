# ChartBarsS

Response status. `ok` means chart arrays are usable; `no_data` means the symbol or range returned no bars; `error` means read `errmsg`.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.ChartBarsSOk

// Open enum: custom values can be created with a direct type cast
custom := components.ChartBarsS("custom_value")
```


## Values

| Name               | Value              |
| ------------------ | ------------------ |
| `ChartBarsSOk`     | ok                 |
| `ChartBarsSNoData` | no_data            |
| `ChartBarsSError`  | error              |