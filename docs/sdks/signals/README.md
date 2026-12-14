# Signals

## Overview

### Available Operations

* [GetBullBear](#getbullbear) - Get Bull & Bear Analysis

## GetBullBear

Retrieve bullish and bearish investment cases including fundamental arguments, technical signals, and analyst opinions for balanced perspective.

### Example Usage

<!-- UsageSnippet language="go" operationID="getBullBearAnalysis" method="get" path="/v1/signals/bull-bear" example="success" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"log"
)

func main() {
    ctx := context.Background()

    s := financedev.New(
        financedev.WithSecurity(components.Security{
            ClientID: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
            ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
        }),
    )

    res, err := s.Signals.GetBullBear(ctx, "AAPL,MSFT", financedev.Pointer[int64](0), financedev.Pointer[int64](100))
    if err != nil {
        log.Fatal(err)
    }
    if res.BullBearAnalysisResponse != nil {
        for {
            // handle items

            res, err = res.Next()

            if err != nil {
                // handle error
            }

            if res == nil {
                break
            }
        }
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                    | Type                                                                                                                                                                                                                         | Required                                                                                                                                                                                                                     | Description                                                                                                                                                                                                                  | Example                                                                                                                                                                                                                      |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                        | :heavy_check_mark:                                                                                                                                                                                                           | The context to use for the request.                                                                                                                                                                                          |                                                                                                                                                                                                                              |
| `symbols`                                                                                                                                                                                                                    | `string`                                                                                                                                                                                                                     | :heavy_check_mark:                                                                                                                                                                                                           | Comma-separated list of ticker symbols                                                                                                                                                                                       | AAPL,MSFT                                                                                                                                                                                                                    |
| `page`                                                                                                                                                                                                                       | `*int64`                                                                                                                                                                                                                     | :heavy_minus_sign:                                                                                                                                                                                                           | Zero-based page number (default: 0). page × pageSize must be less than 100,000; otherwise the API returns HTTP 400 with error code PAGINATION_LIMIT_EXCEEDED. Narrow symbols and restart at page 0 to reduce the result set. | 0                                                                                                                                                                                                                            |
| `pageSize`                                                                                                                                                                                                                   | `*int64`                                                                                                                                                                                                                     | :heavy_minus_sign:                                                                                                                                                                                                           | Number of results per page (default: 100, maximum: 200). page × pageSize must be less than 100,000.                                                                                                                          | 100                                                                                                                                                                                                                          |
| `opts`                                                                                                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                     | :heavy_minus_sign:                                                                                                                                                                                                           | The options for this request.                                                                                                                                                                                                |                                                                                                                                                                                                                              |

### Response

**[*operations.GetBullBearAnalysisResponse](../../models/operations/getbullbearanalysisresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |