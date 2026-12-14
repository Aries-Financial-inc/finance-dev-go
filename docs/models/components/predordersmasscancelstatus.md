# PredOrdersMassCancelStatus

`pending` until the venue answers. `not_sent` means nothing reached the venue.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.PredOrdersMassCancelStatusPending

// Open enum: custom values can be created with a direct type cast
custom := components.PredOrdersMassCancelStatus("custom_value")
```


## Values

| Name                                 | Value                                |
| ------------------------------------ | ------------------------------------ |
| `PredOrdersMassCancelStatusPending`  | pending                              |
| `PredOrdersMassCancelStatusAccepted` | accepted                             |
| `PredOrdersMassCancelStatusRejected` | rejected                             |
| `PredOrdersMassCancelStatusNotSent`  | not_sent                             |