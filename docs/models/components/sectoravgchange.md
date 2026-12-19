# SectorAvgChange

Average percentage move by sector. Use it to compare which sectors are leading or lagging the market.


## Fields

| Field                                                                                           | Type                                                                                            | Required                                                                                        | Description                                                                                     |
| ----------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| `AvgChange`                                                                                     | `*float64`                                                                                      | :heavy_minus_sign:                                                                              | Average percentage change for the sector                                                        |
| `Sector`                                                                                        | `*string`                                                                                       | :heavy_minus_sign:                                                                              | Sector name, such as Technology or Financials. Use it as the label in sector performance views. |
| `TotalMarketCap`                                                                                | `*float64`                                                                                      | :heavy_minus_sign:                                                                              | UNVERIFIED. Combined market capitalization of the sector's constituents.                        |