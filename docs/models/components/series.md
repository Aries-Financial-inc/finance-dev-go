# Series

Time series data for various financial metrics


## Fields

| Field                                                                                     | Type                                                                                      | Required                                                                                  | Description                                                                               |
| ----------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| `Annual`                                                                                  | [*components.Annual](../../models/components/annual.md)                                   | :heavy_minus_sign:                                                                        | Annual financial metrics organized by type                                                |
| `Quarterly`                                                                               | map[string][][components.MetricSeriesPoint](../../models/components/metricseriespoint.md) | :heavy_minus_sign:                                                                        | Quarterly financial metrics, keyed by metric name                                         |