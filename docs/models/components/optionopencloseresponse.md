# OptionOpenCloseResponse

Daily open, high, low, close and volume for an option contract on a given date, including pre-market and after-hours prices.


## Fields

| Field                                               | Type                                                | Required                                            | Description                                         |
| --------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------- |
| `AfterHours`                                        | `*float64`                                          | :heavy_minus_sign:                                  | Last traded price in after-hours session            |
| `Close`                                             | `*float64`                                          | :heavy_minus_sign:                                  | Closing price for the trading session               |
| `Date`                                              | `*string`                                           | :heavy_minus_sign:                                  | Trade date in YYYY-MM-DD format                     |
| `High`                                              | `*float64`                                          | :heavy_minus_sign:                                  | Highest price reached during the trading session    |
| `Low`                                               | `*float64`                                          | :heavy_minus_sign:                                  | Lowest price reached during the trading session     |
| `Open`                                              | `*float64`                                          | :heavy_minus_sign:                                  | Opening price for the trading session               |
| `PreMarket`                                         | `*float64`                                          | :heavy_minus_sign:                                  | Last traded price in pre-market session             |
| `Ticker`                                            | `*string`                                           | :heavy_minus_sign:                                  | OCC option ticker symbol                            |
| `Volume`                                            | `*float64`                                          | :heavy_minus_sign:                                  | Total number of contracts traded during the session |