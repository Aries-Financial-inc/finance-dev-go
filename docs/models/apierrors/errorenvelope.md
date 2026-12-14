# ErrorEnvelope

Prediction-market error envelope. Returned by historical-data and prediction-market reference endpoints on 400/404/500/502.


## Fields

| Field                                                              | Type                                                               | Required                                                           | Description                                                        | Example                                                            |
| ------------------------------------------------------------------ | ------------------------------------------------------------------ | ------------------------------------------------------------------ | ------------------------------------------------------------------ | ------------------------------------------------------------------ |
| `Error`                                                            | [components.AppError](../../models/components/apperror.md)         | :heavy_check_mark:                                                 | Structured application error returned inside an `ErrorEnvelope`.   |                                                                    |
| `Success`                                                          | `bool`                                                             | :heavy_check_mark:                                                 | N/A                                                                | false                                                              |
| `HTTPMeta`                                                         | [components.HTTPMetadata](../../models/components/httpmetadata.md) | :heavy_check_mark:                                                 | N/A                                                                |                                                                    |