# TechnicalIndicatorResponse

Response containing technical indicator values for a symbol.


## Fields

| Field                                                                                                                                    | Type                                                                                                                                     | Required                                                                                                                                 | Description                                                                                                                              |
| ---------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| `Data`                                                                                                                                   | [*components.TechnicalIndicator](../../models/components/technicalindicator.md)                                                          | :heavy_minus_sign:                                                                                                                       | Technical indicator values for a symbol over a time range, as returned by Finnhub; the series present depend on the requested indicator. |