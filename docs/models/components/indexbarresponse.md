# IndexBarResponse

Response containing a single OHLC bar for an index along with the index metadata.


## Fields

| Field                                                                                 | Type                                                                                  | Required                                                                              | Description                                                                           |
| ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| `Bar`                                                                                 | [*components.IndexBarResponseBar](../../models/components/indexbarresponsebar.md)     | :heavy_minus_sign:                                                                    | OHLC bar data for the requested time period                                           |
| `Index`                                                                               | [*components.IndexBarResponseIndex](../../models/components/indexbarresponseindex.md) | :heavy_minus_sign:                                                                    | Index metadata and identification                                                     |