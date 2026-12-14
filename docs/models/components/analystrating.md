# AnalystRating

Analyst ratings summary


## Fields

| Field                                                                | Type                                                                 | Required                                                             | Description                                                          |
| -------------------------------------------------------------------- | -------------------------------------------------------------------- | -------------------------------------------------------------------- | -------------------------------------------------------------------- |
| `AverageReturn`                                                      | `*string`                                                            | :heavy_minus_sign:                                                   | Average return based on analyst recommendations                      |
| `CurrentRating`                                                      | `*string`                                                            | :heavy_minus_sign:                                                   | Current analyst rating (e.g., Buy, Sell, Hold)                       |
| `PriceTarget`                                                        | `*float64`                                                           | :heavy_minus_sign:                                                   | Average price target                                                 |
| `SuccessRate`                                                        | `*string`                                                            | :heavy_minus_sign:                                                   | Historical success rate of analysts                                  |
| `TotalRatings`                                                       | `*int64`                                                             | :heavy_minus_sign:                                                   | Total number of analyst ratings                                      |
| `LastUpdated`                                                        | `*string`                                                            | :heavy_minus_sign:                                                   | When the analyst rating summary was last updated.                    |
| `RecentActionType`                                                   | `*string`                                                            | :heavy_minus_sign:                                                   | Most recent analyst action, e.g. Maintains or Initiates Coverage On. |