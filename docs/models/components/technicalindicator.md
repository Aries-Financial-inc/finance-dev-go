# TechnicalIndicator

Technical indicator values for a symbol over a time range, as returned by Finnhub; the series present depend on the requested indicator.


## Fields

| Field                                                     | Type                                                      | Required                                                  | Description                                               |
| --------------------------------------------------------- | --------------------------------------------------------- | --------------------------------------------------------- | --------------------------------------------------------- |
| `S`                                                       | `*string`                                                 | :heavy_minus_sign:                                        | Status of the response, e.g. ok.                          |
| `T`                                                       | []`int64`                                                 | :heavy_minus_sign:                                        | Timestamps corresponding to each value.                   |
| `O`                                                       | []`float64`                                               | :heavy_minus_sign:                                        | Open prices, one per timestamp in t.                      |
| `H`                                                       | []`float64`                                               | :heavy_minus_sign:                                        | High prices, one per timestamp in t.                      |
| `L`                                                       | []`float64`                                               | :heavy_minus_sign:                                        | Low prices, one per timestamp in t.                       |
| `C`                                                       | []`float64`                                               | :heavy_minus_sign:                                        | Close prices, one per timestamp in t.                     |
| `V`                                                       | []`float64`                                               | :heavy_minus_sign:                                        | Volumes, one per timestamp in t.                          |
| `Sma`                                                     | []`float64`                                               | :heavy_minus_sign:                                        | Simple moving average values, one per timestamp in t.     |
| `Rsi`                                                     | []`float64`                                               | :heavy_minus_sign:                                        | Relative strength index values, one per timestamp in t.   |
| `Macd`                                                    | []`float64`                                               | :heavy_minus_sign:                                        | MACD line values, one per timestamp in t.                 |
| `MacdSignal`                                              | []`float64`                                               | :heavy_minus_sign:                                        | MACD signal line values, one per timestamp in t.          |
| `MacdHist`                                                | []`float64`                                               | :heavy_minus_sign:                                        | MACD histogram values, one per timestamp in t.            |
| `Upperband`                                               | []`float64`                                               | :heavy_minus_sign:                                        | Upper Bollinger band values, one per timestamp in t.      |
| `Middleband`                                              | []`float64`                                               | :heavy_minus_sign:                                        | Middle Bollinger band values, one per timestamp in t.     |
| `Lowerband`                                               | []`float64`                                               | :heavy_minus_sign:                                        | Lower Bollinger band values, one per timestamp in t.      |
| `Adx`                                                     | []`float64`                                               | :heavy_minus_sign:                                        | Average directional index values, one per timestamp in t. |
| `AdditionalProperties`                                    | map[string]`any`                                          | :heavy_minus_sign:                                        | N/A                                                       |