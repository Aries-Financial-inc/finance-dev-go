# OptionSnapshotLastTrade

Latest trade when included (`OptionSnapshotLastTradeDTO`).


## Fields

| Field                                                                 | Type                                                                  | Required                                                              | Description                                                           |
| --------------------------------------------------------------------- | --------------------------------------------------------------------- | --------------------------------------------------------------------- | --------------------------------------------------------------------- |
| `Conditions`                                                          | []`int64`                                                             | :heavy_minus_sign:                                                    | Trade condition codes, as supplied by the market data provider        |
| `DecimalSize`                                                         | optionalnullable.OptionalNullable[`string`]                           | :heavy_minus_sign:                                                    | Trade size as a decimal string, when provided                         |
| `Exchange`                                                            | `*int64`                                                              | :heavy_minus_sign:                                                    | Numeric exchange identifier supplied by the market data provider.     |
| `Price`                                                               | `*float64`                                                            | :heavy_minus_sign:                                                    | Trade price                                                           |
| `SipTimestamp`                                                        | `*int64`                                                              | :heavy_minus_sign:                                                    | SIP timestamp of the trade, as supplied by the market data provider   |
| `Size`                                                                | `*float64`                                                            | :heavy_minus_sign:                                                    | Trade size                                                            |
| `Timeframe`                                                           | `*string`                                                             | :heavy_minus_sign:                                                    | Data timeframe of the trade, as supplied by the market data provider  |
| `ID`                                                                  | `*string`                                                             | :heavy_minus_sign:                                                    | Trade identifier.                                                     |
| `LastUpdated`                                                         | `*int64`                                                              | :heavy_minus_sign:                                                    | Time the last trade was updated, in nanoseconds since the Unix epoch. |