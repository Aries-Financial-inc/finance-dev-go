# QuotesResponseS

Overall quote response status. `ok` means quote data was returned; `error` means the request could not be fulfilled.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.QuotesResponseSOk

// Open enum: custom values can be created with a direct type cast
custom := components.QuotesResponseS("custom_value")
```


## Values

| Name                   | Value                  |
| ---------------------- | ---------------------- |
| `QuotesResponseSOk`    | ok                     |
| `QuotesResponseSError` | error                  |