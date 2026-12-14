# FinancialStatementType

Statement: bs (balance sheet), ic (income), cf (cash flow).

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

value := components.FinancialStatementTypeBs

// Open enum: custom values can be created with a direct type cast
custom := components.FinancialStatementType("custom_value")
```


## Values

| Name                       | Value                      |
| -------------------------- | -------------------------- |
| `FinancialStatementTypeBs` | bs                         |
| `FinancialStatementTypeIc` | ic                         |
| `FinancialStatementTypeCf` | cf                         |