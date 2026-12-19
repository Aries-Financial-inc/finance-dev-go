# RevenueBreakdownAxis

Revenue breakdown along a single dimension such as product or geography.


## Fields

| Field                                                                                          | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `Axis`                                                                                         | `*string`                                                                                      | :heavy_minus_sign:                                                                             | XBRL axis identifier (e.g., product line, geography)                                           |
| `Data`                                                                                         | [][components.RevenueBreakdownDataPoint](../../models/components/revenuebreakdowndatapoint.md) | :heavy_minus_sign:                                                                             | Array of revenue data points for this axis                                                     |
| `Label`                                                                                        | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Human-readable label for the axis                                                              |