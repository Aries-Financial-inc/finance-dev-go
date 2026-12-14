# EquityDetailsDTOPutCall

Option contract type. Empty for non-option instruments. Accepts long or short form:
- `CALL` or `C` — call option (right to buy at strike).
- `PUT` or `P` — put option (right to sell at strike).

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.EquityDetailsDTOPutCallPut

// Open enum: custom values can be created with a direct type cast
custom := components.EquityDetailsDTOPutCall("custom_value")
```


## Values

| Name                          | Value                         |
| ----------------------------- | ----------------------------- |
| `EquityDetailsDTOPutCallPut`  | PUT                           |
| `EquityDetailsDTOPutCallCall` | CALL                          |
| `EquityDetailsDTOPutCallP`    | P                             |
| `EquityDetailsDTOPutCallC`    | C                             |