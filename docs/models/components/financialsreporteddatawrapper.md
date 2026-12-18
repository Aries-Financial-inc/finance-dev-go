# FinancialsReportedDataWrapper

Company identifiers and the list of reported SEC filings.


## Fields

| Field                                                                    | Type                                                                     | Required                                                                 | Description                                                              |
| ------------------------------------------------------------------------ | ------------------------------------------------------------------------ | ------------------------------------------------------------------------ | ------------------------------------------------------------------------ |
| `Cik`                                                                    | `*string`                                                                | :heavy_minus_sign:                                                       | Central Index Key assigned by the SEC                                    |
| `Data`                                                                   | [][components.ReportedFiling](../../models/components/reportedfiling.md) | :heavy_minus_sign:                                                       | Array of reported filings with financial data                            |
| `Symbol`                                                                 | `*string`                                                                | :heavy_minus_sign:                                                       | Stock ticker symbol                                                      |