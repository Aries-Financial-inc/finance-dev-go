# RejectReason

Set when `status` is `rejected`.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.RejectReasonNotSupported

// Open enum: custom values can be created with a direct type cast
custom := components.RejectReason("custom_value")
```


## Values

| Name                          | Value                         |
| ----------------------------- | ----------------------------- |
| `RejectReasonNotSupported`    | not_supported                 |
| `RejectReasonUnknownSecurity` | unknown_security              |
| `RejectReasonOther`           | other                         |
| `RejectReasonBusinessReject`  | business_reject               |