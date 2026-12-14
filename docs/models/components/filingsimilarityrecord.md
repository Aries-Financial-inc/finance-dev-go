# FilingSimilarityRecord

Cosine similarity scores between a filing and the prior comparable filing, by 10-K section.


## Fields

| Field                                                      | Type                                                       | Required                                                   | Description                                                |
| ---------------------------------------------------------- | ---------------------------------------------------------- | ---------------------------------------------------------- | ---------------------------------------------------------- |
| `AcceptedDate`                                             | `*string`                                                  | :heavy_minus_sign:                                         | Date when the SEC accepted the filing                      |
| `AccessNumber`                                             | `*string`                                                  | :heavy_minus_sign:                                         | SEC accession number                                       |
| `Cik`                                                      | `*string`                                                  | :heavy_minus_sign:                                         | Central Index Key                                          |
| `FiledDate`                                                | `*string`                                                  | :heavy_minus_sign:                                         | Date when filed with SEC                                   |
| `FilingURL`                                                | `*string`                                                  | :heavy_minus_sign:                                         | URL to the complete filing                                 |
| `Form`                                                     | `*string`                                                  | :heavy_minus_sign:                                         | Type of SEC form                                           |
| `Item1`                                                    | `*float64`                                                 | :heavy_minus_sign:                                         | Cosine similarity score for Item 1 (Business) section      |
| `Item1a`                                                   | `*float64`                                                 | :heavy_minus_sign:                                         | Cosine similarity score for Item 1A (Risk Factors) section |
| `Item2`                                                    | `*float64`                                                 | :heavy_minus_sign:                                         | Cosine similarity score for Item 2 (Properties) section    |
| `Item7`                                                    | `*float64`                                                 | :heavy_minus_sign:                                         | Cosine similarity score for Item 7 (MD&A) section          |
| `Item7a`                                                   | `*float64`                                                 | :heavy_minus_sign:                                         | Cosine similarity score for Item 7A (Market Risk) section  |
| `ReportURL`                                                | `*string`                                                  | :heavy_minus_sign:                                         | URL to the formatted report                                |