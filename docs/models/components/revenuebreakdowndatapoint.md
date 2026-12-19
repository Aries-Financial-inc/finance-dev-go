# RevenueBreakdownDataPoint

Revenue for a single segment along a breakdown axis.


## Fields

| Field                                         | Type                                          | Required                                      | Description                                   |
| --------------------------------------------- | --------------------------------------------- | --------------------------------------------- | --------------------------------------------- |
| `Label`                                       | `*string`                                     | :heavy_minus_sign:                            | Label for the revenue segment                 |
| `Member`                                      | `*string`                                     | :heavy_minus_sign:                            | XBRL member identifier for the segment        |
| `Percentage`                                  | `*float64`                                    | :heavy_minus_sign:                            | Percentage of total revenue from this segment |
| `Unit`                                        | `*string`                                     | :heavy_minus_sign:                            | Unit of measurement (e.g., USD)               |
| `Value`                                       | `*float64`                                    | :heavy_minus_sign:                            | Revenue value for this segment                |