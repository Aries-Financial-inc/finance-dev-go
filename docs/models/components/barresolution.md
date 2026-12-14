# BarResolution

Bar size: minutes (`1`, `5`, `15`, `30`, `60`), or daily, weekly, or monthly (`D`, `W`, `M`).

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.BarResolutionOne

// Open enum: custom values can be created with a direct type cast
custom := components.BarResolution("custom_value")
```


## Values

| Name                   | Value                  |
| ---------------------- | ---------------------- |
| `BarResolutionOne`     | 1                      |
| `BarResolutionFive`    | 5                      |
| `BarResolutionFifteen` | 15                     |
| `BarResolutionThirty`  | 30                     |
| `BarResolutionSixty`   | 60                     |
| `BarResolutionD`       | D                      |
| `BarResolutionW`       | W                      |
| `BarResolutionM`       | M                      |