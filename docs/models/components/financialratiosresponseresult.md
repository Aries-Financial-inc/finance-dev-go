# FinancialRatiosResponseResult


## Fields

| Field                                                 | Type                                                  | Required                                              | Description                                           |
| ----------------------------------------------------- | ----------------------------------------------------- | ----------------------------------------------------- | ----------------------------------------------------- |
| `AverageVolume`                                       | `*int64`                                              | :heavy_minus_sign:                                    | Average trading volume in shares                      |
| `Cash`                                                | `*float64`                                            | :heavy_minus_sign:                                    | Cash ratio                                            |
| `Cik`                                                 | `*string`                                             | :heavy_minus_sign:                                    | SEC Central Index Key of the company                  |
| `Current`                                             | `*float64`                                            | :heavy_minus_sign:                                    | Current ratio (current assets to current liabilities) |
| `Date`                                                | `*string`                                             | :heavy_minus_sign:                                    | Date the ratios were calculated for (YYYY-MM-DD)      |
| `DebtToEquity`                                        | `*float64`                                            | :heavy_minus_sign:                                    | Debt-to-equity ratio                                  |
| `DividendYield`                                       | `*float64`                                            | :heavy_minus_sign:                                    | Dividend yield                                        |
| `EarningsPerShare`                                    | `*float64`                                            | :heavy_minus_sign:                                    | Earnings per share                                    |
| `EnterpriseValue`                                     | `*int64`                                              | :heavy_minus_sign:                                    | Enterprise value                                      |
| `EvToEbitda`                                          | `*float64`                                            | :heavy_minus_sign:                                    | Enterprise value to EBITDA ratio                      |
| `EvToSales`                                           | `*float64`                                            | :heavy_minus_sign:                                    | Enterprise value to sales ratio                       |
| `FreeCashFlow`                                        | `*int64`                                              | :heavy_minus_sign:                                    | Free cash flow                                        |
| `MarketCap`                                           | `*int64`                                              | :heavy_minus_sign:                                    | Market capitalization                                 |
| `Price`                                               | `*float64`                                            | :heavy_minus_sign:                                    | Stock price used to compute the ratios                |
| `PriceToBook`                                         | `*float64`                                            | :heavy_minus_sign:                                    | Price-to-book (P/B) ratio                             |
| `PriceToCashFlow`                                     | `*float64`                                            | :heavy_minus_sign:                                    | Price-to-cash-flow ratio                              |
| `PriceToEarnings`                                     | `*float64`                                            | :heavy_minus_sign:                                    | Price-to-earnings (P/E) ratio                         |
| `PriceToFreeCashFlow`                                 | `*float64`                                            | :heavy_minus_sign:                                    | Price-to-free-cash-flow ratio                         |
| `PriceToSales`                                        | `*float64`                                            | :heavy_minus_sign:                                    | Price-to-sales (P/S) ratio                            |
| `Quick`                                               | `*float64`                                            | :heavy_minus_sign:                                    | Quick ratio (liquid assets to current liabilities)    |
| `ReturnOnAssets`                                      | `*float64`                                            | :heavy_minus_sign:                                    | Return on assets                                      |
| `ReturnOnEquity`                                      | `*float64`                                            | :heavy_minus_sign:                                    | Return on equity                                      |
| `Ticker`                                              | `*string`                                             | :heavy_minus_sign:                                    | Stock ticker symbol                                   |