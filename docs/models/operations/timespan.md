# Timespan

Time span unit for each aggregate bar, such as minute, hour, day, week, month, quarter, or year when supported.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/operations"
)

value := operations.TimespanSecond

// Open enum: custom values can be created with a direct type cast
custom := operations.Timespan("custom_value")
```


## Values

| Name              | Value             |
| ----------------- | ----------------- |
| `TimespanSecond`  | second            |
| `TimespanMinute`  | minute            |
| `TimespanHour`    | hour              |
| `TimespanDay`     | day               |
| `TimespanWeek`    | week              |
| `TimespanMonth`   | month             |
| `TimespanQuarter` | quarter           |
| `TimespanYear`    | year              |