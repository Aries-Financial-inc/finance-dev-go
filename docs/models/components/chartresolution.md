# ChartResolution

How long each candle/bar on the chart should cover. Two families of values are supported:

**Intraday (minute bars)** — `1`, `3`, `5`, `15`, `30`, `45`, `60`, `120`, `180`, `240` — the number is the bar's length in minutes (e.g. `5` = five-minute bars, `60` = hourly).

**Daily and longer** — `D` / `1D` = daily, `W` / `1W` = weekly, `M` / `1M` = monthly, `3M` / `6M` / `12M` = three-/six-/twelve-month bars.

For tick-based bars (bars that close every N trades instead of every N minutes), use [Tick-Based Chart Data](/api-reference/chart/get-tick-history) instead — tick resolutions are also accepted here; use tick-history for countback and cursor pagination.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.ChartResolutionOne

// Open enum: custom values can be created with a direct type cast
custom := components.ChartResolution("custom_value")
```


## Values

| Name                                 | Value                                |
| ------------------------------------ | ------------------------------------ |
| `ChartResolutionOne`                 | 1                                    |
| `ChartResolutionThree`               | 3                                    |
| `ChartResolutionFive`                | 5                                    |
| `ChartResolutionFifteen`             | 15                                   |
| `ChartResolutionThirty`              | 30                                   |
| `ChartResolutionFortyFive`           | 45                                   |
| `ChartResolutionSixty`               | 60                                   |
| `ChartResolutionOneHundredAndTwenty` | 120                                  |
| `ChartResolutionOneHundredAndEighty` | 180                                  |
| `ChartResolutionTwoHundredAndForty`  | 240                                  |
| `ChartResolutionD`                   | D                                    |
| `ChartResolutionW`                   | W                                    |
| `ChartResolutionM`                   | M                                    |
| `ChartResolutionOneD`                | 1D                                   |
| `ChartResolutionOneW`                | 1W                                   |
| `ChartResolutionOneM`                | 1M                                   |
| `ChartResolutionThreeM`              | 3M                                   |
| `ChartResolutionSixM`                | 6M                                   |
| `ChartResolutionTwelveM`             | 12M                                  |
| `ChartResolutionOneT`                | 1T                                   |
| `ChartResolutionFiveT`               | 5T                                   |
| `ChartResolutionTenT`                | 10T                                  |
| `ChartResolutionTwentyFiveT`         | 25T                                  |
| `ChartResolutionFiftyT`              | 50T                                  |
| `ChartResolutionOneHundredT`         | 100T                                 |
| `ChartResolutionTwoHundredAndFiftyT` | 250T                                 |
| `ChartResolutionFiveHundredT`        | 500T                                 |
| `ChartResolutionOneThousandT`        | 1000T                                |