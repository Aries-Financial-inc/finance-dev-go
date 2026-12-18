# EarningSurprise


## Fields

| Field                                         | Type                                          | Required                                      | Description                                   |
| --------------------------------------------- | --------------------------------------------- | --------------------------------------------- | --------------------------------------------- |
| `Actual`                                      | `*float64`                                    | :heavy_minus_sign:                            | Reported actual earnings per share            |
| `Estimate`                                    | `*float64`                                    | :heavy_minus_sign:                            | Analyst consensus earnings per share estimate |
| `Period`                                      | `*string`                                     | :heavy_minus_sign:                            | End date of the reporting period              |
| `Quarter`                                     | `*int64`                                      | :heavy_minus_sign:                            | Fiscal quarter number                         |
| `Surprise`                                    | `*float64`                                    | :heavy_minus_sign:                            | Difference between actual and estimate        |
| `SurprisePercent`                             | `*float64`                                    | :heavy_minus_sign:                            | Surprise as a percentage of the estimate      |
| `Symbol`                                      | `*string`                                     | :heavy_minus_sign:                            | Stock ticker symbol                           |
| `Year`                                        | `*int64`                                      | :heavy_minus_sign:                            | Fiscal year                                   |