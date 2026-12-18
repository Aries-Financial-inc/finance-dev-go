# FilingsSimilarityIndexDataWrapper

Similarity index data for a company, identified by CIK and symbol.


## Fields

| Field                                                                                    | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `Cik`                                                                                    | `*string`                                                                                | :heavy_minus_sign:                                                                       | Central Index Key                                                                        |
| `Similarity`                                                                             | [][components.FilingSimilarityRecord](../../models/components/filingsimilarityrecord.md) | :heavy_minus_sign:                                                                       | Array of filing similarity records with cosine similarity scores                         |
| `Symbol`                                                                                 | `*string`                                                                                | :heavy_minus_sign:                                                                       | Stock ticker symbol                                                                      |