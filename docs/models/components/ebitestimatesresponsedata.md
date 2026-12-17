# EbitEstimatesResponseData


## Fields

| Field                                                    | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `EbitAvg`                                                | `*int64`                                                 | :heavy_minus_sign:                                       | Average analyst EBIT estimate for the period             |
| `EbitHigh`                                               | `*int64`                                                 | :heavy_minus_sign:                                       | Highest analyst EBIT estimate for the period             |
| `EbitLow`                                                | `*int64`                                                 | :heavy_minus_sign:                                       | Lowest analyst EBIT estimate for the period              |
| `NumberAnalysts`                                         | `*int64`                                                 | :heavy_minus_sign:                                       | Number of analysts contributing to the estimate          |
| `Period`                                                 | `*string`                                                | :heavy_minus_sign:                                       | End date of the reporting period the estimate applies to |
| `Quarter`                                                | `*int64`                                                 | :heavy_minus_sign:                                       | Fiscal quarter of the period; 0 for annual estimates     |
| `Year`                                                   | `*int64`                                                 | :heavy_minus_sign:                                       | Fiscal year of the period                                |