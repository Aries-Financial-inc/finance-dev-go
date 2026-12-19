# DividendsResponse

Paginated response containing dividend events.


## Fields

| Field                                                                           | Type                                                                            | Required                                                                        | Description                                                                     |
| ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| `NextURL`                                                                       | `*string`                                                                       | :heavy_minus_sign:                                                              | Opaque pagination URL for the next page of results when more data is available. |
| `RequestID`                                                                     | `*string`                                                                       | :heavy_minus_sign:                                                              | Provider request identifier for tracing and support.                            |
| `Results`                                                                       | [][components.DividendItem](../../models/components/dividenditem.md)            | :heavy_minus_sign:                                                              | Array of dividend payment events.                                               |
| `Status`                                                                        | `*string`                                                                       | :heavy_minus_sign:                                                              | Provider response status.                                                       |