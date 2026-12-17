# GetEquityDetailsResponse

Wrapper for GET /v1/marketdata/equities/details: `data` for successful symbols, `errors` when applicable.


## Fields

| Field                                                                         | Type                                                                          | Required                                                                      | Description                                                                   |
| ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `Data`                                                                        | [][components.EquityDetailsDTO](../../models/components/equitydetailsdto.md)  | :heavy_minus_sign:                                                            | Symbols that returned a non-empty snapshot with valid quote data              |
| `Errors`                                                                      | [][components.SymbolError](../../models/components/symbolerror.md)            | :heavy_minus_sign:                                                            | Per-symbol error entries when a requested symbol cannot be included in `data` |