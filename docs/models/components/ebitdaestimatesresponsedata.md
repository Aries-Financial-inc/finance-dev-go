# EbitdaEstimatesResponseData


## Fields

| Field                                                    | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `EbitdaAvg`                                              | `*int64`                                                 | :heavy_minus_sign:                                       | Average analyst EBITDA estimate for the period           |
| `EbitdaHigh`                                             | `*int64`                                                 | :heavy_minus_sign:                                       | Highest analyst EBITDA estimate for the period           |
| `EbitdaLow`                                              | `*int64`                                                 | :heavy_minus_sign:                                       | Lowest analyst EBITDA estimate for the period            |
| `NumberAnalysts`                                         | `*int64`                                                 | :heavy_minus_sign:                                       | Number of analysts contributing to the estimate          |
| `Period`                                                 | `*string`                                                | :heavy_minus_sign:                                       | End date of the reporting period the estimate applies to |
| `Quarter`                                                | `*int64`                                                 | :heavy_minus_sign:                                       | Fiscal quarter of the period; 0 for annual estimates     |
| `Year`                                                   | `*int64`                                                 | :heavy_minus_sign:                                       | Fiscal year of the period                                |