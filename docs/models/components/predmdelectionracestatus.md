# PredMdElectionRaceStatus

`open` while it trades, `closed` once trading has ended and the result is not yet known, `resolved` once the venue has settled it.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.PredMdElectionRaceStatusOpen

// Open enum: custom values can be created with a direct type cast
custom := components.PredMdElectionRaceStatus("custom_value")
```


## Values

| Name                               | Value                              |
| ---------------------------------- | ---------------------------------- |
| `PredMdElectionRaceStatusOpen`     | open                               |
| `PredMdElectionRaceStatusClosed`   | closed                             |
| `PredMdElectionRaceStatusResolved` | resolved                           |