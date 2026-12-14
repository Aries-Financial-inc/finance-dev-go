# IndexChartBarsResponse

Response containing chart bars for an index along with the index metadata.


## Fields

| Field                                                        | Type                                                         | Required                                                     | Description                                                  |
| ------------------------------------------------------------ | ------------------------------------------------------------ | ------------------------------------------------------------ | ------------------------------------------------------------ |
| `ChartBars`                                                  | [][components.ChartBar](../../models/components/chartbar.md) | :heavy_minus_sign:                                           | Array of historical chart bars                               |
| `Currency`                                                   | `*string`                                                    | :heavy_minus_sign:                                           | Currency in which the index is quoted                        |
| `IndexGroup`                                                 | `*string`                                                    | :heavy_minus_sign:                                           | Index group classification                                   |
| `IndexName`                                                  | `*string`                                                    | :heavy_minus_sign:                                           | Full name of the index                                       |
| `Symbol`                                                     | `*string`                                                    | :heavy_minus_sign:                                           | Index ticker symbol                                          |
| `Timing`                                                     | `*string`                                                    | :heavy_minus_sign:                                           | Data timing type (RealTime or Delayed)                       |
| `Valoren`                                                    | `*string`                                                    | :heavy_minus_sign:                                           | Swiss securities identification number (Valoren)             |