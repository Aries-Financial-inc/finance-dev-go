# IpoItem

A single IPO calendar entry.


## Fields

| Field                                            | Type                                             | Required                                         | Description                                      |
| ------------------------------------------------ | ------------------------------------------------ | ------------------------------------------------ | ------------------------------------------------ |
| `Date`                                           | `*string`                                        | :heavy_minus_sign:                               | Expected or actual IPO date in YYYY-MM-DD format |
| `Exchange`                                       | `*string`                                        | :heavy_minus_sign:                               | Stock exchange where the IPO will list           |
| `Name`                                           | `*string`                                        | :heavy_minus_sign:                               | Company name                                     |
| `PriceFrom`                                      | `*float64`                                       | :heavy_minus_sign:                               | Minimum price per share in the IPO price range   |
| `PriceTo`                                        | `*float64`                                       | :heavy_minus_sign:                               | Maximum price per share in the IPO price range   |
| `Status`                                         | `*string`                                        | :heavy_minus_sign:                               | IPO status (expected, priced, filed, withdrawn)  |
| `Symbol`                                         | `*string`                                        | :heavy_minus_sign:                               | Stock ticker symbol for the IPO                  |
| `TotalSharesValue`                               | `*float64`                                       | :heavy_minus_sign:                               | Total value of shares offered in the IPO         |