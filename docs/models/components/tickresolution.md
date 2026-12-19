# TickResolution

Tick bar size: the number of trades that make up one bar. For example, `100T` closes a new bar every 100 trades, regardless of how much time that takes. Larger values (e.g. `1000T`) smooth out noise and are better suited to a wider chart view; smaller values (e.g. `1T`, one trade per bar) show every individual trade and suit a zoomed-in view.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.TickResolutionOneT

// Open enum: custom values can be created with a direct type cast
custom := components.TickResolution("custom_value")
```


## Values

| Name                                | Value                               |
| ----------------------------------- | ----------------------------------- |
| `TickResolutionOneT`                | 1T                                  |
| `TickResolutionFiveT`               | 5T                                  |
| `TickResolutionTenT`                | 10T                                 |
| `TickResolutionTwentyFiveT`         | 25T                                 |
| `TickResolutionFiftyT`              | 50T                                 |
| `TickResolutionOneHundredT`         | 100T                                |
| `TickResolutionTwoHundredAndFiftyT` | 250T                                |
| `TickResolutionFiveHundredT`        | 500T                                |
| `TickResolutionOneThousandT`        | 1000T                               |