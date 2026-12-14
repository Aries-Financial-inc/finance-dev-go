# UpgradeDowngrade


## Fields

| Field                                                 | Type                                                  | Required                                              | Description                                           |
| ----------------------------------------------------- | ----------------------------------------------------- | ----------------------------------------------------- | ----------------------------------------------------- |
| `Action`                                              | `*string`                                             | :heavy_minus_sign:                                    | Type of rating action, such as up, down, init or main |
| `Company`                                             | `*string`                                             | :heavy_minus_sign:                                    | Name of the firm that issued the rating change        |
| `FromGrade`                                           | `*string`                                             | :heavy_minus_sign:                                    | Previous rating                                       |
| `GradeTime`                                           | `*int64`                                              | :heavy_minus_sign:                                    | Time of the rating change as a Unix timestamp         |
| `Symbol`                                              | `*string`                                             | :heavy_minus_sign:                                    | Stock ticker symbol                                   |
| `ToGrade`                                             | `*string`                                             | :heavy_minus_sign:                                    | New rating                                            |