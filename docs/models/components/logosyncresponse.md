# LogoSyncResponse

Paginated response containing logo records for bulk sync.


## Fields

| Field                                                                                | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `Data`                                                                               | [][components.LogoSyncResponseData](../../models/components/logosyncresponsedata.md) | :heavy_minus_sign:                                                                   | Array of logo records                                                                |
| `HasMore`                                                                            | `*bool`                                                                              | :heavy_minus_sign:                                                                   | Whether more pages are available                                                     |
| `Ok`                                                                                 | `*bool`                                                                              | :heavy_minus_sign:                                                                   | Request success status                                                               |
| `Page`                                                                               | `*int64`                                                                             | :heavy_minus_sign:                                                                   | Current page number                                                                  |
| `PageSize`                                                                           | `*int64`                                                                             | :heavy_minus_sign:                                                                   | Number of records per page                                                           |