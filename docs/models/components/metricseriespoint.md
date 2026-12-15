# MetricSeriesPoint

Single data point of a company metric time series.


## Fields

| Field                                               | Type                                                | Required                                            | Description                                         |
| --------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------- |
| `Period`                                            | `*string`                                           | :heavy_minus_sign:                                  | Time period for the metric value (e.g., 2023-12-31) |
| `V`                                                 | optionalnullable.OptionalNullable[`float64`]        | :heavy_minus_sign:                                  | Metric value for the period                         |