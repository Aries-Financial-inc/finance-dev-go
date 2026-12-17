# PredOrdersOrderReport

One venue execution report against the order. Quantities and prices are omitted when the venue did not send them for that report type.


## Fields

| Field                                          | Type                                           | Required                                       | Description                                    | Example                                        |
| ---------------------------------------------- | ---------------------------------------------- | ---------------------------------------------- | ---------------------------------------------- | ---------------------------------------------- |
| `AvgPx`                                        | `*string`                                      | :heavy_minus_sign:                             | Exact decimal as a string.                     | 0.54                                           |
| `BustedAt`                                     | [*time.Time](https://pkg.go.dev/time#Time)     | :heavy_minus_sign:                             | Set when the venue later cancelled this trade. |                                                |
| `CumQty`                                       | `*string`                                      | :heavy_minus_sign:                             | Exact decimal as a string.                     | 10                                             |
| `ExecID`                                       | `string`                                       | :heavy_check_mark:                             | N/A                                            |                                                |
| `ExecType`                                     | `string`                                       | :heavy_check_mark:                             | N/A                                            | trade                                          |
| `LastPx`                                       | `*string`                                      | :heavy_minus_sign:                             | Exact decimal as a string.                     | 0.54                                           |
| `LastQty`                                      | `*string`                                      | :heavy_minus_sign:                             | Exact decimal as a string.                     | 10                                             |
| `LeavesQty`                                    | `*string`                                      | :heavy_minus_sign:                             | Exact decimal as a string.                     | 0                                              |
| `Status`                                       | `string`                                       | :heavy_check_mark:                             | N/A                                            | filled                                         |
| `Text`                                         | `*string`                                      | :heavy_minus_sign:                             | N/A                                            |                                                |
| `TransactTime`                                 | [time.Time](https://pkg.go.dev/time#Time)      | :heavy_check_mark:                             | N/A                                            |                                                |