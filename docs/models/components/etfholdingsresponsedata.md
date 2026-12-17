# EtfHoldingsResponseData

ETF holdings payload.


## Fields

| Field                                                      | Type                                                       | Required                                                   | Description                                                |
| ---------------------------------------------------------- | ---------------------------------------------------------- | ---------------------------------------------------------- | ---------------------------------------------------------- |
| `Holdings`                                                 | [][components.Holding](../../models/components/holding.md) | :heavy_minus_sign:                                         | List of holdings in the ETF.                               |
| `NumberOfHoldings`                                         | `*int64`                                                   | :heavy_minus_sign:                                         | Total number of holdings in the ETF.                       |
| `Symbol`                                                   | `*string`                                                  | :heavy_minus_sign:                                         | ETF ticker symbol.                                         |
| `AtDate`                                                   | `*string`                                                  | :heavy_minus_sign:                                         | Date the holdings were reported, YYYY-MM-DD.               |