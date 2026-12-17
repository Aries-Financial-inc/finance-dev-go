# Certainty

How sure order entry is of `state`. Anything other than `certain` means the order's state could not be confirmed; `certaintyReason` says why.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.CertaintyCertain

// Open enum: custom values can be created with a direct type cast
custom := components.Certainty("custom_value")
```


## Values

| Name                        | Value                       |
| --------------------------- | --------------------------- |
| `CertaintyCertain`          | certain                     |
| `CertaintyUnknownUnacked`   | unknown_unacked             |
| `CertaintyUnknownGap`       | unknown_gap                 |
| `CertaintyUnknownStoreLost` | unknown_store_lost          |