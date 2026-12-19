# CongressionalTradingResponseData


## Fields

| Field                                                       | Type                                                        | Required                                                    | Description                                                 |
| ----------------------------------------------------------- | ----------------------------------------------------------- | ----------------------------------------------------------- | ----------------------------------------------------------- |
| `AmountFrom`                                                | `*float64`                                                  | :heavy_minus_sign:                                          | Lower bound of the reported transaction amount.             |
| `AmountTo`                                                  | `*float64`                                                  | :heavy_minus_sign:                                          | Upper bound of the reported transaction amount.             |
| `AssetName`                                                 | `*string`                                                   | :heavy_minus_sign:                                          | Name of the asset.                                          |
| `FilingDate`                                                | `*string`                                                   | :heavy_minus_sign:                                          | Date the disclosure was filed, as returned by the provider. |
| `Name`                                                      | `*string`                                                   | :heavy_minus_sign:                                          | Name of the representative.                                 |
| `OwnerType`                                                 | `*string`                                                   | :heavy_minus_sign:                                          | Type of owner of the asset.                                 |
| `Position`                                                  | `*string`                                                   | :heavy_minus_sign:                                          | Position of the representative.                             |
| `Symbol`                                                    | `*string`                                                   | :heavy_minus_sign:                                          | Company ticker symbol.                                      |
| `TransactionDate`                                           | `*string`                                                   | :heavy_minus_sign:                                          | Date of the transaction, as returned by the provider.       |
| `TransactionType`                                           | `*string`                                                   | :heavy_minus_sign:                                          | Type of transaction, such as Sale or Purchase.              |