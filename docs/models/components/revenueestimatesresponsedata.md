# RevenueEstimatesResponseData


## Fields

| Field                                                    | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `NumberAnalysts`                                         | `*int64`                                                 | :heavy_minus_sign:                                       | Number of analysts contributing to the estimate          |
| `Period`                                                 | `*string`                                                | :heavy_minus_sign:                                       | End date of the reporting period the estimate applies to |
| `Quarter`                                                | `*int64`                                                 | :heavy_minus_sign:                                       | Fiscal quarter of the period; 0 for annual estimates     |
| `RevenueAvg`                                             | `*int64`                                                 | :heavy_minus_sign:                                       | Average analyst revenue estimate for the period          |
| `RevenueHigh`                                            | `*int64`                                                 | :heavy_minus_sign:                                       | Highest analyst revenue estimate for the period          |
| `RevenueLow`                                             | `*int64`                                                 | :heavy_minus_sign:                                       | Lowest analyst revenue estimate for the period           |
| `Year`                                                   | `*int64`                                                 | :heavy_minus_sign:                                       | Fiscal year of the period                                |