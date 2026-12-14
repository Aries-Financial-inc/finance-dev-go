# TenderOfferIdentifierType

Which kind of identifier you are filtering by. Provide the matching value in the identifier field:
- `Symbol` — exchange ticker (e.g. `AAPL`).
- `CUSIP` — 9-character U.S./Canadian security identifier.
- `ISIN` — 12-character international identifier.
- `SEDOL` — 7-character UK identifier.
- `Valoren` — Swiss identifier.
- `FIGI` — Bloomberg Financial Instrument Global Identifier.
- `CompositeFIGI` — country-level composite FIGI.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.TenderOfferIdentifierTypeSymbol

// Open enum: custom values can be created with a direct type cast
custom := components.TenderOfferIdentifierType("custom_value")
```


## Values

| Name                                     | Value                                    |
| ---------------------------------------- | ---------------------------------------- |
| `TenderOfferIdentifierTypeSymbol`        | Symbol                                   |
| `TenderOfferIdentifierTypeCusip`         | CUSIP                                    |
| `TenderOfferIdentifierTypeIsin`          | ISIN                                     |
| `TenderOfferIdentifierTypeSedol`         | SEDOL                                    |
| `TenderOfferIdentifierTypeValoren`       | Valoren                                  |
| `TenderOfferIdentifierTypeFigi`          | FIGI                                     |
| `TenderOfferIdentifierTypeCompositeFigi` | CompositeFIGI                            |