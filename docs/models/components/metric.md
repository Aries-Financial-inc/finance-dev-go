# Metric

Current financial metrics and ratios (dynamic object with various metric keys)


## Fields

| Field                                                                | Type                                                                 | Required                                                             | Description                                                          |
| -------------------------------------------------------------------- | -------------------------------------------------------------------- | -------------------------------------------------------------------- | -------------------------------------------------------------------- |
| `TenDayAverageTradingVolume`                                         | `*float64`                                                           | :heavy_minus_sign:                                                   | Average daily trading volume over the last 10 days                   |
| `FiftyTwoWeekHigh`                                                   | `*float64`                                                           | :heavy_minus_sign:                                                   | Highest stock price in the last 52 weeks                             |
| `FiftyTwoWeekLow`                                                    | `*float64`                                                           | :heavy_minus_sign:                                                   | Lowest stock price in the last 52 weeks                              |
| `FiftyTwoWeekLowDate`                                                | `*string`                                                            | :heavy_minus_sign:                                                   | Date when the 52-week low was reached, YYYY-MM-DD.                   |
| `FiftyTwoWeekPriceReturnDaily`                                       | `*float64`                                                           | :heavy_minus_sign:                                                   | Price return over the last 52 weeks (daily calculation)              |
| `Beta`                                                               | `*float64`                                                           | :heavy_minus_sign:                                                   | Stock's beta coefficient measuring volatility relative to the market |
| `FiftyTwoWeekHighDate`                                               | `*string`                                                            | :heavy_minus_sign:                                                   | Date when the 52-week high was reached, YYYY-MM-DD.                  |
| `AdditionalProperties`                                               | map[string]`*float64`                                                | :heavy_minus_sign:                                                   | N/A                                                                  |