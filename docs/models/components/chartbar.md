# ChartBar


## Fields

| Field                                                | Type                                                 | Required                                             | Description                                          |
| ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- |
| `AdjustmentRatio`                                    | `*int64`                                             | :heavy_minus_sign:                                   | Price adjustment ratio for corporate actions         |
| `Close`                                              | `*float64`                                           | :heavy_minus_sign:                                   | Closing index value for the bar period               |
| `Currency`                                           | `*string`                                            | :heavy_minus_sign:                                   | Currency of the bar data                             |
| `EndDate`                                            | `*string`                                            | :heavy_minus_sign:                                   | Bar end date in MM/DD/YYYY format                    |
| `EndTime`                                            | `*string`                                            | :heavy_minus_sign:                                   | Bar end time in HH:MM:SS AM/PM format                |
| `High`                                               | `*float64`                                           | :heavy_minus_sign:                                   | Highest index value during the bar period            |
| `Low`                                                | `*float64`                                           | :heavy_minus_sign:                                   | Lowest index value during the bar period             |
| `Open`                                               | `*float64`                                           | :heavy_minus_sign:                                   | Opening index value for the bar period               |
| `Session`                                            | `*string`                                            | :heavy_minus_sign:                                   | Trading session type (Market, PreMarket, PostMarket) |
| `StartDate`                                          | `*string`                                            | :heavy_minus_sign:                                   | Bar start date in MM/DD/YYYY format                  |
| `StartTime`                                          | `*string`                                            | :heavy_minus_sign:                                   | Bar start time in HH:MM:SS AM/PM format              |
| `Trades`                                             | `*int64`                                             | :heavy_minus_sign:                                   | Number of trades during the bar period               |
| `Twap`                                               | `*float64`                                           | :heavy_minus_sign:                                   | Time-Weighted Average Price for the bar period       |
| `UtcOffset`                                          | `*int64`                                             | :heavy_minus_sign:                                   | UTC time offset in hours                             |
| `Volume`                                             | `*int64`                                             | :heavy_minus_sign:                                   | Trading volume during the bar period                 |
| `Vwap`                                               | `*float64`                                           | :heavy_minus_sign:                                   | Volume-Weighted Average Price for the bar period     |