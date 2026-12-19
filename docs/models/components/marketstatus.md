# MarketStatus

Current trading status of a market.


## Fields

| Field                                                                          | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `Exchange`                                                                     | `*string`                                                                      | :heavy_minus_sign:                                                             | Exchange code (e.g., US, TO, L)                                                |
| `IsOpen`                                                                       | `*bool`                                                                        | :heavy_minus_sign:                                                             | Whether the market is currently open for trading                               |
| `Session`                                                                      | `*string`                                                                      | :heavy_minus_sign:                                                             | Current trading session (pre-market, regular, after-hours, or empty if closed) |
| `Timestamp`                                                                    | `*int64`                                                                       | :heavy_minus_sign:                                                             | Unix timestamp of the status data                                              |
| `Timezone`                                                                     | `*string`                                                                      | :heavy_minus_sign:                                                             | Timezone of the exchange (e.g., America/New_York)                              |