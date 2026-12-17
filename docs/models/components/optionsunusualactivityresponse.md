# OptionsUnusualActivityResponse

Response for GET /v1/options/unusual_activity/{symbol}. Contains unusual activity trades and optional pagination pointer.


## Fields

| Field                                                                                              | Type                                                                                               | Required                                                                                           | Description                                                                                        |
| -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `NextPage`                                                                                         | optionalnullable.OptionalNullable[`string`]                                                        | :heavy_minus_sign:                                                                                 | Absolute link to the next page when more results are available.                                    |
| `Trades`                                                                                           | [][components.OptionsUnusualActivityTrade](../../models/components/optionsunusualactivitytrade.md) | :heavy_minus_sign:                                                                                 | List of unusual options activity trades                                                            |