# Profile

Descriptive and fundamental attributes of the ETF.


## Fields

| Field                                                    | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `AssetClass`                                             | `*string`                                                | :heavy_minus_sign:                                       | Asset class of the ETF.                                  |
| `Aum`                                                    | `*int64`                                                 | :heavy_minus_sign:                                       | Assets under management of the ETF.                      |
| `AvgVolume`                                              | `*int64`                                                 | :heavy_minus_sign:                                       | Average trading volume of the ETF.                       |
| `Cusip`                                                  | `*string`                                                | :heavy_minus_sign:                                       | CUSIP identifier of the ETF.                             |
| `Description`                                            | `*string`                                                | :heavy_minus_sign:                                       | Text description of the ETF.                             |
| `Domicile`                                               | `*string`                                                | :heavy_minus_sign:                                       | Domicile of the ETF.                                     |
| `EtfCompany`                                             | `*string`                                                | :heavy_minus_sign:                                       | Company that manages or issues the ETF.                  |
| `ExpenseRatio`                                           | `*float64`                                               | :heavy_minus_sign:                                       | Expense ratio of the ETF.                                |
| `InceptionDate`                                          | `*string`                                                | :heavy_minus_sign:                                       | Inception date of the ETF as a string from the provider. |
| `InvestmentSegment`                                      | `*string`                                                | :heavy_minus_sign:                                       | Investment segment of the ETF.                           |
| `Isin`                                                   | `*string`                                                | :heavy_minus_sign:                                       | ISIN identifier of the ETF.                              |
| `Logo`                                                   | `*string`                                                | :heavy_minus_sign:                                       | URL of the ETF logo image.                               |
| `Name`                                                   | `*string`                                                | :heavy_minus_sign:                                       | Name of the ETF.                                         |
| `Nav`                                                    | `*float64`                                               | :heavy_minus_sign:                                       | Net asset value of the ETF.                              |
| `NavCurrency`                                            | `*string`                                                | :heavy_minus_sign:                                       | Currency in which the net asset value is quoted.         |
| `PriceToBook`                                            | `*float64`                                               | :heavy_minus_sign:                                       | Price-to-book ratio of the ETF.                          |
| `PriceToEarnings`                                        | `*float64`                                               | :heavy_minus_sign:                                       | Price-to-earnings ratio of the ETF.                      |
| `TrackingIndex`                                          | `*string`                                                | :heavy_minus_sign:                                       | Index tracked by the ETF.                                |
| `Website`                                                | `*string`                                                | :heavy_minus_sign:                                       | URL of the ETF website.                                  |