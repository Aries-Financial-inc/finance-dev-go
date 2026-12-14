# InflationResponseResult


## Fields

| Field                                | Type                                 | Required                             | Description                          |
| ------------------------------------ | ------------------------------------ | ------------------------------------ | ------------------------------------ |
| `Cpi`                                | `*float64`                           | :heavy_minus_sign:                   | Consumer Price Index                 |
| `CpiCore`                            | `*float64`                           | :heavy_minus_sign:                   | Core CPI (excluding food and energy) |
| `CpiYearOverYear`                    | `*float64`                           | :heavy_minus_sign:                   | CPI year-over-year change            |
| `Date`                               | `*string`                            | :heavy_minus_sign:                   | Reference date (YYYY-MM-DD)          |
| `Pce`                                | `*float64`                           | :heavy_minus_sign:                   | Personal Consumption Expenditures    |
| `PceCore`                            | `*float64`                           | :heavy_minus_sign:                   | Core PCE                             |
| `PceSpending`                        | `*float64`                           | :heavy_minus_sign:                   | PCE spending                         |