# InsiderTransaction

Single insider trading transaction reported on SEC Form 4.


## Fields

| Field                                                            | Type                                                             | Required                                                         | Description                                                      |
| ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- |
| `Change`                                                         | `*int64`                                                         | :heavy_minus_sign:                                               | Net change in shares held after the transaction                  |
| `FilingDate`                                                     | `*string`                                                        | :heavy_minus_sign:                                               | Date when the Form 4 was filed with the SEC in YYYY-MM-DD format |
| `Name`                                                           | `*string`                                                        | :heavy_minus_sign:                                               | Name of the insider (executive, director, or beneficial owner)   |
| `Share`                                                          | `*int64`                                                         | :heavy_minus_sign:                                               | Number of shares involved in the transaction                     |
| `Symbol`                                                         | `*string`                                                        | :heavy_minus_sign:                                               | Stock ticker symbol                                              |
| `TransactionCode`                                                | `*string`                                                        | :heavy_minus_sign:                                               | SEC transaction code (P=Purchase, S=Sale, A=Award, etc.)         |
| `TransactionDate`                                                | `*string`                                                        | :heavy_minus_sign:                                               | Date when the transaction occurred in YYYY-MM-DD format          |
| `TransactionPrice`                                               | `*float64`                                                       | :heavy_minus_sign:                                               | Price per share at which the transaction was executed            |