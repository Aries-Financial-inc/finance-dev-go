# Ticker


## Fields

| Field                                                         | Type                                                          | Required                                                      | Description                                                   |
| ------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------- |
| `Day`                                                         | [*components.Day](../../models/components/day.md)             | :heavy_minus_sign:                                            | Current day aggregate                                         |
| `LastQuote`                                                   | [*components.LastQuote](../../models/components/lastquote.md) | :heavy_minus_sign:                                            | Last quote information                                        |
| `LastTrade`                                                   | [*components.LastTrade](../../models/components/lasttrade.md) | :heavy_minus_sign:                                            | Last trade information                                        |
| `Min`                                                         | [*components.Min](../../models/components/min.md)             | :heavy_minus_sign:                                            | Latest minute aggregate                                       |
| `PrevDay`                                                     | [*components.PrevDay](../../models/components/prevday.md)     | :heavy_minus_sign:                                            | Previous day aggregate                                        |
| `Ticker`                                                      | `*string`                                                     | :heavy_minus_sign:                                            | Ticker symbol                                                 |
| `TodaysChange`                                                | `*float64`                                                    | :heavy_minus_sign:                                            | Today's change                                                |
| `TodaysChangePerc`                                            | `*float64`                                                    | :heavy_minus_sign:                                            | Today's change percent                                        |
| `Updated`                                                     | `*int64`                                                      | :heavy_minus_sign:                                            | Last updated timestamp                                        |