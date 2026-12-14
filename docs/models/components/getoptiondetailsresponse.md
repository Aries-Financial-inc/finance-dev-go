# GetOptionDetailsResponse

Wrapper for GET /v1/marketdata/options/details: `data` for successful symbols, `errors` when applicable.


## Fields

| Field                                                                         | Type                                                                          | Required                                                                      | Description                                                                   |
| ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `Data`                                                                        | [][components.OptionDetailsDTO](../../models/components/optiondetailsdto.md)  | :heavy_minus_sign:                                                            | Option contracts that returned a pricing snapshot                             |
| `Errors`                                                                      | [][components.SymbolError](../../models/components/symbolerror.md)            | :heavy_minus_sign:                                                            | Per-symbol error entries when a requested symbol cannot be included in `data` |