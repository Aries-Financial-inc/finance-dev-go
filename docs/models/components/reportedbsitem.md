# ReportedBSItem

Single balance sheet line item from a reported filing.


## Fields

| Field                                                   | Type                                                    | Required                                                | Description                                             |
| ------------------------------------------------------- | ------------------------------------------------------- | ------------------------------------------------------- | ------------------------------------------------------- |
| `Concept`                                               | `*string`                                               | :heavy_minus_sign:                                      | XBRL concept tag identifier for the financial line item |
| `Label`                                                 | `*string`                                               | :heavy_minus_sign:                                      | Human-readable label for the financial line item        |
| `Unit`                                                  | `*string`                                               | :heavy_minus_sign:                                      | Unit of measurement (e.g., USD, shares)                 |
| `Value`                                                 | `*float64`                                              | :heavy_minus_sign:                                      | Numerical value of the financial line item              |