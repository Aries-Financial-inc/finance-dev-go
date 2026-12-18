# SortBy

Result order. `none` (default): a q match first, then symbol ascending, at every level, so pages are stable. `openInterest`: by open interest from the venue's last daily prices file, each type by its own total, with a q match first; contracts with no open interest come last. Any other value returns 400 INVALID_SORT_BY.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/operations"
)

value := operations.SortByNone

// Open enum: custom values can be created with a direct type cast
custom := operations.SortBy("custom_value")
```


## Values

| Name                 | Value                |
| -------------------- | -------------------- |
| `SortByNone`         | none                 |
| `SortByOpenInterest` | openInterest         |