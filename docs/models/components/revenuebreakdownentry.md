# RevenueBreakdownEntry

Revenue breakdown for a single SEC filing.


## Fields

| Field                                                                                 | Type                                                                                  | Required                                                                              | Description                                                                           |
| ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| `AccessNumber`                                                                        | `*string`                                                                             | :heavy_minus_sign:                                                                    | SEC accession number for the filing                                                   |
| `Breakdown`                                                                           | [*components.RevenueBreakdownInner](../../models/components/revenuebreakdowninner.md) | :heavy_minus_sign:                                                                    | Total revenue for a reporting period with its breakdown by axis.                      |