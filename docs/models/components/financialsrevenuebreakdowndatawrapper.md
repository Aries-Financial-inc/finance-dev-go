# FinancialsRevenueBreakdownDataWrapper

Company identifiers and revenue breakdown entries from SEC filings.


## Fields

| Field                                                                                  | Type                                                                                   | Required                                                                               | Description                                                                            |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `Cik`                                                                                  | `*string`                                                                              | :heavy_minus_sign:                                                                     | Central Index Key assigned by the SEC.                                                 |
| `Data`                                                                                 | [][components.RevenueBreakdownEntry](../../models/components/revenuebreakdownentry.md) | :heavy_minus_sign:                                                                     | Revenue breakdown entries by filing.                                                   |
| `Symbol`                                                                               | `*string`                                                                              | :heavy_minus_sign:                                                                     | Stock ticker symbol.                                                                   |