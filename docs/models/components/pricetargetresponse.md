# PriceTargetResponse

Analyst price target consensus for a stock (high, low, mean, median and analyst count), sourced from Finnhub.


## Fields

| Field                                                       | Type                                                        | Required                                                    | Description                                                 |
| ----------------------------------------------------------- | ----------------------------------------------------------- | ----------------------------------------------------------- | ----------------------------------------------------------- |
| `LastUpdated`                                               | `*string`                                                   | :heavy_minus_sign:                                          | Time the consensus was last updated, as reported by Finnhub |
| `NumberAnalysts`                                            | `*int64`                                                    | :heavy_minus_sign:                                          | Number of analysts contributing to the consensus            |
| `Symbol`                                                    | `*string`                                                   | :heavy_minus_sign:                                          | Stock ticker symbol                                         |
| `TargetHigh`                                                | `*float64`                                                  | :heavy_minus_sign:                                          | Highest analyst price target                                |
| `TargetLow`                                                 | `*float64`                                                  | :heavy_minus_sign:                                          | Lowest analyst price target                                 |
| `TargetMean`                                                | `*float64`                                                  | :heavy_minus_sign:                                          | Mean analyst price target                                   |
| `TargetMedian`                                              | `*float64`                                                  | :heavy_minus_sign:                                          | Median analyst price target                                 |