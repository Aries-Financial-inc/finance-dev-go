# PredMdHistoryResponse


## Fields

| Field                                                            | Type                                                             | Required                                                         | Description                                                      |
| ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- |
| `Count`                                                          | `int64`                                                          | :heavy_check_mark:                                               | N/A                                                              |
| `From`                                                           | [*time.Time](https://pkg.go.dev/time#Time)                       | :heavy_minus_sign:                                               | N/A                                                              |
| `Symbol`                                                         | `string`                                                         | :heavy_check_mark:                                               | N/A                                                              |
| `Ticks`                                                          | [][components.PredMdTick](../../models/components/predmdtick.md) | :heavy_check_mark:                                               | N/A                                                              |
| `To`                                                             | [*time.Time](https://pkg.go.dev/time#Time)                       | :heavy_minus_sign:                                               | N/A                                                              |