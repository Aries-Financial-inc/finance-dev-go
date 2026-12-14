# OptionSnapshotContractDetails

Static contract metadata (`OptionSnapshotDetailsDTO`).


## Fields

| Field                                                             | Type                                                              | Required                                                          | Description                                                       |
| ----------------------------------------------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------- |
| `ContractType`                                                    | `*string`                                                         | :heavy_minus_sign:                                                | Contract type (for example call or put).                          |
| `ExerciseStyle`                                                   | `*string`                                                         | :heavy_minus_sign:                                                | Exercise style of the contract (for example american or european) |
| `ExpirationDate`                                                  | `*string`                                                         | :heavy_minus_sign:                                                | Expiration date (ISO date string).                                |
| `SharesPerContract`                                               | `*float64`                                                        | :heavy_minus_sign:                                                | Number of shares of the underlying covered by one contract        |
| `StrikePrice`                                                     | `*float64`                                                        | :heavy_minus_sign:                                                | Strike price of the contract                                      |
| `Ticker`                                                          | `*string`                                                         | :heavy_minus_sign:                                                | OCC-format options ticker.                                        |