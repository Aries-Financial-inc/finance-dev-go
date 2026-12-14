# InflationExpectationsResponseResult


## Fields

| Field                                                | Type                                                 | Required                                             | Description                                          |
| ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- |
| `Date`                                               | `*string`                                            | :heavy_minus_sign:                                   | Reference date (YYYY-MM-DD)                          |
| `ForwardYears5To10`                                  | `*float64`                                           | :heavy_minus_sign:                                   | Forward inflation expectation covering years 5 to 10 |
| `Market10Year`                                       | `*float64`                                           | :heavy_minus_sign:                                   | Market-implied 10-year inflation expectation         |
| `Market5Year`                                        | `*float64`                                           | :heavy_minus_sign:                                   | Market-implied 5-year inflation expectation          |
| `Model10Year`                                        | `*float64`                                           | :heavy_minus_sign:                                   | Model-based 10-year inflation expectation            |
| `Model1Year`                                         | `*float64`                                           | :heavy_minus_sign:                                   | Model-based 1-year inflation expectation             |
| `Model30Year`                                        | `*float64`                                           | :heavy_minus_sign:                                   | Model-based 30-year inflation expectation            |
| `Model5Year`                                         | `*float64`                                           | :heavy_minus_sign:                                   | Model-based 5-year inflation expectation             |