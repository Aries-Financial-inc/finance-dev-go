# IndexBarResponseBar

OHLC bar data for the requested time period


## Fields

| Field                                                       | Type                                                        | Required                                                    | Description                                                 |
| ----------------------------------------------------------- | ----------------------------------------------------------- | ----------------------------------------------------------- | ----------------------------------------------------------- |
| `Close`                                                     | `*float64`                                                  | :heavy_minus_sign:                                          | Closing index value for the bar period                      |
| `EndDate`                                                   | `*string`                                                   | :heavy_minus_sign:                                          | Bar end date in MM/DD/YYYY format                           |
| `EndTime`                                                   | `*string`                                                   | :heavy_minus_sign:                                          | Bar end time in HH:MM AM/PM format                          |
| `High`                                                      | `*float64`                                                  | :heavy_minus_sign:                                          | Highest index value during the bar period                   |
| `Low`                                                       | `*float64`                                                  | :heavy_minus_sign:                                          | Lowest index value during the bar period                    |
| `Open`                                                      | `*float64`                                                  | :heavy_minus_sign:                                          | Opening index value for the bar period                      |
| `StartDate`                                                 | `*string`                                                   | :heavy_minus_sign:                                          | Bar start date in MM/DD/YYYY format                         |
| `StartTime`                                                 | `*string`                                                   | :heavy_minus_sign:                                          | Bar start time in HH:MM AM/PM format                        |
| `UtcOffset`                                                 | `*int64`                                                    | :heavy_minus_sign:                                          | UTC time offset in hours (e.g., -5 for EST)                 |
| `Volume`                                                    | `*int64`                                                    | :heavy_minus_sign:                                          | Trading volume during the bar period (may be 0 for indices) |