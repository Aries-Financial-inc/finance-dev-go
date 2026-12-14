# Predictions.History

## Overview

### Available Operations

* [Get](#get) - Get historical ticks for a single symbol
* [BatchGet](#batchget) - Batch historical ticks for up to 5 symbols

## Get

Returns prediction-market YES/NO price history for a single symbol. Time range is optional; omit both `from` and `to` to use the service default. `from`/`to` accept RFC3339 strings (e.g. `2026-04-01T00:00:00Z`) or Unix seconds/milliseconds.

### Example Usage

<!-- UsageSnippet language="go" operationID="getHistory" method="get" path="/v1/predictions/historical-data" -->
```go
package main

import(
	"context"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New()

    res, err := s.Predictions.History.Get(ctx, "HORC_1126_Republican", financedev.Pointer("2026-04-01T00:00:00Z"), financedev.Pointer("2026-04-20T00:00:00Z"), financedev.Pointer[int64](500))
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                       | Type                                                            | Required                                                        | Description                                                     | Example                                                         |
| --------------------------------------------------------------- | --------------------------------------------------------------- | --------------------------------------------------------------- | --------------------------------------------------------------- | --------------------------------------------------------------- |
| `ctx`                                                           | [context.Context](https://pkg.go.dev/context#Context)           | :heavy_check_mark:                                              | The context to use for the request.                             |                                                                 |
| `symbol`                                                        | `string`                                                        | :heavy_check_mark:                                              | N/A                                                             | HORC_1126_Republican                                            |
| `from`                                                          | `*string`                                                       | :heavy_minus_sign:                                              | RFC3339 timestamp or Unix seconds/milliseconds.                 | 2026-04-01T00:00:00Z                                            |
| `to`                                                            | `*string`                                                       | :heavy_minus_sign:                                              | RFC3339 timestamp or Unix seconds/milliseconds.                 | 2026-04-20T00:00:00Z                                            |
| `limit`                                                         | `*int64`                                                        | :heavy_minus_sign:                                              | 0 or omitted means 10000; values above 10000 are clamped to it. | 500                                                             |
| `opts`                                                          | [][operations.Option](../../models/operations/option.md)        | :heavy_minus_sign:                                              | The options for this request.                                   |                                                                 |

### Response

**[*operations.GetHistoryResponse](../../models/operations/gethistoryresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400                     | application/json        |
| apierrors.ErrorEnvelope | 502                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## BatchGet

Returns historical ticks for multiple symbols in one request. Each query may carry its own optional `from`/`to`/`limit`. Maximum 5 queries per call.

### Example Usage

<!-- UsageSnippet language="go" operationID="getHistoryBatch" method="post" path="/v1/predictions/historical-data/batch" -->
```go
package main

import(
	"context"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/types"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New()

    res, err := s.Predictions.History.BatchGet(ctx, components.PredMdBatchHistoryRequest{
        Queries: []components.PredMdHistoryRequest{
            components.PredMdHistoryRequest{
                From: types.MustNewTimeFromString("2026-04-01T00:00:00Z"),
                Limit: financedev.Pointer[int64](500),
                Symbol: "HORC_1126_Republican",
                To: types.MustNewTimeFromString("2026-04-20T00:00:00Z"),
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                    | Type                                                                                         | Required                                                                                     | Description                                                                                  |
| -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `ctx`                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                        | :heavy_check_mark:                                                                           | The context to use for the request.                                                          |
| `request`                                                                                    | [components.PredMdBatchHistoryRequest](../../models/components/predmdbatchhistoryrequest.md) | :heavy_check_mark:                                                                           | The request object to use for the request.                                                   |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.GetHistoryBatchResponse](../../models/operations/gethistorybatchresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400                     | application/json        |
| apierrors.ErrorEnvelope | 502                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |