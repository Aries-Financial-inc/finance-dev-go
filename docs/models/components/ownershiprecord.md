# OwnershipRecord

Ownership record of an institutional investor or fund in a security.


## Fields

| Field                                              | Type                                               | Required                                           | Description                                        |
| -------------------------------------------------- | -------------------------------------------------- | -------------------------------------------------- | -------------------------------------------------- |
| `Change`                                           | `*int64`                                           | :heavy_minus_sign:                                 | Change in share count from previous filing         |
| `FilingDate`                                       | `*string`                                          | :heavy_minus_sign:                                 | Date of the regulatory filing in YYYY-MM-DD format |
| `Name`                                             | `*string`                                          | :heavy_minus_sign:                                 | Name of the institutional investor or fund         |
| `PercentOfShares`                                  | `*float64`                                         | :heavy_minus_sign:                                 | Percentage of total outstanding shares held        |
| `Share`                                            | `*int64`                                           | :heavy_minus_sign:                                 | Number of shares held                              |
| `Source`                                           | `*string`                                          | :heavy_minus_sign:                                 | Source of the ownership data (e.g., 13F, 13G)      |