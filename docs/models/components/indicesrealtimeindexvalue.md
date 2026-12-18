# IndicesRealtimeIndexValue

Realtime OHLC and change fields for an index quote.


## Fields

| Field                                                         | Type                                                          | Required                                                      | Description                                                   |
| ------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------- |
| `ChangeFromOpen`                                              | `*float64`                                                    | :heavy_minus_sign:                                            | Change in the index value from the session open.              |
| `ChangeFromPreviousClose`                                     | `*float64`                                                    | :heavy_minus_sign:                                            | Change in the index value from the previous close.            |
| `Close`                                                       | `*float64`                                                    | :heavy_minus_sign:                                            | Current / last close value                                    |
| `Date`                                                        | `*string`                                                     | :heavy_minus_sign:                                            | Session date in source format (locale-specific)               |
| `High`                                                        | `*float64`                                                    | :heavy_minus_sign:                                            | Highest index value for the session.                          |
| `High52Weeks`                                                 | `*float64`                                                    | :heavy_minus_sign:                                            | 52-week high                                                  |
| `Last`                                                        | `*float64`                                                    | :heavy_minus_sign:                                            | Last traded value                                             |
| `Low`                                                         | `*float64`                                                    | :heavy_minus_sign:                                            | Lowest index value for the session.                           |
| `Low52Weeks`                                                  | `*float64`                                                    | :heavy_minus_sign:                                            | 52-week low                                                   |
| `Open`                                                        | `*float64`                                                    | :heavy_minus_sign:                                            | Opening value of the index for the session.                   |
| `PercentChangeFromOpen`                                       | `*float64`                                                    | :heavy_minus_sign:                                            | Percentage change in the index value from the session open.   |
| `PercentChangeFromPreviousClose`                              | `*float64`                                                    | :heavy_minus_sign:                                            | Percentage change in the index value from the previous close. |
| `PreviousClose`                                               | `*float64`                                                    | :heavy_minus_sign:                                            | Closing value of the index on the previous trading day.       |
| `PreviousCloseDate`                                           | `*string`                                                     | :heavy_minus_sign:                                            | Prior close date in source format                             |
| `Time`                                                        | `*string`                                                     | :heavy_minus_sign:                                            | Quote time in source format                                   |
| `UtcOffset`                                                   | `*int64`                                                      | :heavy_minus_sign:                                            | UTC offset in hours                                           |
| `Volume`                                                      | `*int64`                                                      | :heavy_minus_sign:                                            | Volume (may be 0 for some indices)                            |