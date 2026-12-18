# GetPredictionOrderResponseBody

Standard success envelope used by all success responses. `data` is endpoint-specific.


## Fields

| Field                                                                                 | Type                                                                                  | Required                                                                              | Description                                                                           | Example                                                                               |
| ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| `Data`                                                                                | [*components.PredOrdersOrderDetail](../../models/components/predordersorderdetail.md) | :heavy_minus_sign:                                                                    | An order and every venue report against it, read from one snapshot.                   |                                                                                       |
| `Success`                                                                             | `bool`                                                                                | :heavy_check_mark:                                                                    | N/A                                                                                   | true                                                                                  |