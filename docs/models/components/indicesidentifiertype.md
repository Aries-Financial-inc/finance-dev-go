# IndicesIdentifierType

Which kind of identifier you are sending in `identifier` / `identifiers`. Provide the matching value:
- `Symbol` — index ticker (e.g. `SPX.IND_CBOM`). Default.
- `CIK` — SEC Central Index Key.
- `CUSIP` — 9-character U.S./Canadian security identifier.
- `ISIN` — 12-character international identifier.
- `Valoren` — Swiss security identifier.
- `SEDOL` — 7-character UK identifier.
- `FIGI` — Bloomberg Financial Instrument Global Identifier.
- `CompositeFIGI` — country-level composite FIGI.

## Example Usage

```go
import (
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

value := components.IndicesIdentifierTypeSymbol

// Open enum: custom values can be created with a direct type cast
custom := components.IndicesIdentifierType("custom_value")
```


## Values

| Name                                 | Value                                |
| ------------------------------------ | ------------------------------------ |
| `IndicesIdentifierTypeSymbol`        | Symbol                               |
| `IndicesIdentifierTypeCik`           | CIK                                  |
| `IndicesIdentifierTypeCusip`         | CUSIP                                |
| `IndicesIdentifierTypeIsin`          | ISIN                                 |
| `IndicesIdentifierTypeValoren`       | Valoren                              |
| `IndicesIdentifierTypeSedol`         | SEDOL                                |
| `IndicesIdentifierTypeFigi`          | FIGI                                 |
| `IndicesIdentifierTypeCompositeFigi` | CompositeFIGI                        |