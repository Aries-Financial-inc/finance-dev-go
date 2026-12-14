# Precision

How long each chart bar covers. Pair with `period` to set the exact size. Allowed values: `Minute` or `Minutes` for minute bars; `Hour` or `Hours` for hour bars. Other nonempty values, including `Daily`, `Day`, `Days`, and `Week`, return HTTP 400 with code `VALIDATION_ERROR` and precision error: "field 'precision' must be one of: Minute Minutes Hour Hours".

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/operations"
)

value := operations.PrecisionMinute

// Open enum: custom values can be created with a direct type cast
custom := operations.Precision("custom_value")
```


## Values

| Name               | Value              |
| ------------------ | ------------------ |
| `PrecisionMinute`  | Minute             |
| `PrecisionMinutes` | Minutes            |
| `PrecisionHour`    | Hour               |
| `PrecisionHours`   | Hours              |