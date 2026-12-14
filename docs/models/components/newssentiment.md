# NewsSentiment

News sentiment and buzz metrics for a company from Finnhub.


## Fields

| Field                                                         | Type                                                          | Required                                                      | Description                                                   |
| ------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------- |
| `Buzz`                                                        | [*components.Buzz](../../models/components/buzz.md)           | :heavy_minus_sign:                                            | News buzz metrics for the company.                            |
| `CompanyNewsScore`                                            | `*float64`                                                    | :heavy_minus_sign:                                            | News score for the company.                                   |
| `SectorAverageBullishPercent`                                 | `*float64`                                                    | :heavy_minus_sign:                                            | Average bullish percent across the company's sector.          |
| `SectorAverageNewsScore`                                      | `*float64`                                                    | :heavy_minus_sign:                                            | Average news score across the company's sector.               |
| `Sentiment`                                                   | [*components.Sentiment](../../models/components/sentiment.md) | :heavy_minus_sign:                                            | News sentiment breakdown.                                     |
| `Symbol`                                                      | `*string`                                                     | :heavy_minus_sign:                                            | Ticker symbol the sentiment applies to.                       |