# ListPredictionMassCancelsRequest


## Fields

| Field                                                         | Type                                                          | Required                                                      | Description                                                   | Example                                                       |
| ------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------- |
| `AccountID`                                                   | `string`                                                      | :heavy_check_mark:                                            | The account. Every order on it is covered, whoever placed it. | ACCOUNT-0001                                                  |
| `Limit`                                                       | `*int64`                                                      | :heavy_minus_sign:                                            | Mass cancels per page. Values above 200 are clamped to 200.   |                                                               |
| `Cursor`                                                      | `*string`                                                     | :heavy_minus_sign:                                            | `nextCursor` from the previous page.                          |                                                               |