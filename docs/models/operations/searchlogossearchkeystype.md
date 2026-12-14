# SearchLogosSearchKeysType

Tells the API how to interpret the value you send in `searchKeys`. Allowed values:
- `firm_id` — the value is a firm/company internal ID.
- `firm` — the value is the firm/company name.

## Example Usage

```go
import (
	"github.com/Aries-Financial-inc/finance-dev-go/models/operations"
)

value := operations.SearchLogosSearchKeysTypeSymbol

// Open enum: custom values can be created with a direct type cast
custom := operations.SearchLogosSearchKeysType("custom_value")
```


## Values

| Name                              | Value                             |
| --------------------------------- | --------------------------------- |
| `SearchLogosSearchKeysTypeSymbol` | symbol                            |
| `SearchLogosSearchKeysTypeCik`    | cik                               |
| `SearchLogosSearchKeysTypeCusip`  | cusip                             |
| `SearchLogosSearchKeysTypeIsin`   | isin                              |