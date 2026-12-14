# PredMdContractParty

The candidate's party from the venue: `D` Democratic, `R` Republican, `I` independent, `O` any other. `null` on a contract that is not a candidate.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.PredMdContractPartyD

// Open enum: custom values can be created with a direct type cast
custom := components.PredMdContractParty("custom_value")
```


## Values

| Name                   | Value                  |
| ---------------------- | ---------------------- |
| `PredMdContractPartyD` | D                      |
| `PredMdContractPartyR` | R                      |
| `PredMdContractPartyI` | I                      |
| `PredMdContractPartyO` | O                      |