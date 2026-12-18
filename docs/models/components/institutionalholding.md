# InstitutionalHolding

Single holding in an institutional investor's portfolio or in a security's institutional ownership.


## Fields

| Field                                                             | Type                                                              | Required                                                          | Description                                                       |
| ----------------------------------------------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------- |
| `Change`                                                          | `*int64`                                                          | :heavy_minus_sign:                                                | Change in share count from previous quarter                       |
| `Cusip`                                                           | `*string`                                                         | :heavy_minus_sign:                                                | CUSIP identifier for the security                                 |
| `Name`                                                            | `*string`                                                         | :heavy_minus_sign:                                                | Name of the security or company                                   |
| `PutCall`                                                         | `*string`                                                         | :heavy_minus_sign:                                                | Type of option position (PUT, CALL, or empty for stock positions) |
| `Share`                                                           | `*int64`                                                          | :heavy_minus_sign:                                                | Number of shares held                                             |
| `Symbol`                                                          | `*string`                                                         | :heavy_minus_sign:                                                | Stock ticker symbol                                               |
| `Value`                                                           | `*float64`                                                        | :heavy_minus_sign:                                                | Market value of the holding in USD                                |