# Holding


## Fields

| Field                                                        | Type                                                         | Required                                                     | Description                                                  |
| ------------------------------------------------------------ | ------------------------------------------------------------ | ------------------------------------------------------------ | ------------------------------------------------------------ |
| `AssetType`                                                  | `*string`                                                    | :heavy_minus_sign:                                           | Asset type of the holding.                                   |
| `Cusip`                                                      | `*string`                                                    | :heavy_minus_sign:                                           | CUSIP identifier of the holding.                             |
| `Isin`                                                       | `*string`                                                    | :heavy_minus_sign:                                           | ISIN identifier of the holding.                              |
| `Name`                                                       | `*string`                                                    | :heavy_minus_sign:                                           | Name of the holding.                                         |
| `Percent`                                                    | `*float64`                                                   | :heavy_minus_sign:                                           | Portfolio weight of the holding as reported by the provider. |
| `Share`                                                      | `*float64`                                                   | :heavy_minus_sign:                                           | Number of shares held.                                       |
| `Symbol`                                                     | `*string`                                                    | :heavy_minus_sign:                                           | Ticker symbol of the holding.                                |
| `Value`                                                      | `*float64`                                                   | :heavy_minus_sign:                                           | Market value of the holding as reported by the provider.     |