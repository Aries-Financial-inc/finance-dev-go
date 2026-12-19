# OptionContractsResponse

Response containing the call and put option contracts for an underlying symbol and expiration date.


## Fields

| Field                                                | Type                                                 | Required                                             | Description                                          |
| ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- |
| `Calls`                                              | [][components.Call](../../models/components/call.md) | :heavy_minus_sign:                                   | Call option contracts for the expiration date        |
| `ExpiryDate`                                         | [*types.Date](../../types/date.md)                   | :heavy_minus_sign:                                   | Expiration date YYYY-MM-DD                           |
| `Puts`                                               | [][components.Put](../../models/components/put.md)   | :heavy_minus_sign:                                   | Put option contracts for the expiration date         |
| `Symbol`                                             | `*string`                                            | :heavy_minus_sign:                                   | Underlying symbol                                    |