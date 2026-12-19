# ExDestination

Where the order was routed for execution. Useful for support diagnostics and advanced routing displays.
- `MNGD` — Managed routing (Aries chooses the best venue automatically).
- `MNGDFTE` — Managed routing with fill-then-end (extended) handling.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.ExDestinationMngd

// Open enum: custom values can be created with a direct type cast
custom := components.ExDestination("custom_value")
```


## Values

| Name                   | Value                  |
| ---------------------- | ---------------------- |
| `ExDestinationMngd`    | MNGD                   |
| `ExDestinationMngdfte` | MNGDFTE                |