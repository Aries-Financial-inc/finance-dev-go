# SecFiling

A single SEC filing with its accession number, form type, dates and document URLs.


## Fields

| Field                                                | Type                                                 | Required                                             | Description                                          |
| ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- |
| `AcceptedDate`                                       | `*string`                                            | :heavy_minus_sign:                                   | Date and time when the SEC accepted the filing       |
| `AccessNumber`                                       | `*string`                                            | :heavy_minus_sign:                                   | SEC accession number uniquely identifying the filing |
| `Cik`                                                | `*string`                                            | :heavy_minus_sign:                                   | Central Index Key assigned by the SEC                |
| `FiledDate`                                          | `*string`                                            | :heavy_minus_sign:                                   | Date when the filing was submitted to the SEC        |
| `FilingURL`                                          | `*string`                                            | :heavy_minus_sign:                                   | URL to the complete filing on SEC EDGAR              |
| `Form`                                               | `*string`                                            | :heavy_minus_sign:                                   | Type of SEC form (e.g., 10-K, 10-Q, 8-K)             |
| `ReportURL`                                          | `*string`                                            | :heavy_minus_sign:                                   | URL to the formatted report document                 |
| `Symbol`                                             | `*string`                                            | :heavy_minus_sign:                                   | Stock ticker symbol                                  |