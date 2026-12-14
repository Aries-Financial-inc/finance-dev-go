# PredMdContractHitParty

The candidate's party from the venue: `D` Democratic, `R` Republican, `I` independent, `O` any other. `null` on a contract that is not a candidate.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.PredMdContractHitPartyD

// Open enum: custom values can be created with a direct type cast
custom := components.PredMdContractHitParty("custom_value")
```


## Values

| Name                      | Value                     |
| ------------------------- | ------------------------- |
| `PredMdContractHitPartyD` | D                         |
| `PredMdContractHitPartyR` | R                         |
| `PredMdContractHitPartyI` | I                         |
| `PredMdContractHitPartyO` | O                         |