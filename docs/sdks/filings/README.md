# Filings

## Overview

### Available Operations

* [GetSec](#getsec) - Get SEC Filings
* [GetSimilarityIndex](#getsimilarityindex) - Get Filings Similarity Index

## GetSec

Retrieve Securities and Exchange Commission (SEC) filings including 10-K annual reports, 10-Q quarterly reports, 8-K current reports, and proxy statements.

### Example Usage

<!-- UsageSnippet language="go" operationID="getSecFilings" method="get" path="/v1/filings/sec" example="default" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/models/operations"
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

    res, err := s.Filings.GetSec(ctx, operations.GetSecFilingsRequest{
        Symbol: financedev.Pointer("AAPL"),
        Form: financedev.Pointer("10-K"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.SecFilingsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `request`                                                                          | [operations.GetSecFilingsRequest](../../models/operations/getsecfilingsrequest.md) | :heavy_check_mark:                                                                 | The request object to use for the request.                                         |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.GetSecFilingsResponse](../../models/operations/getsecfilingsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetSimilarityIndex

Retrieve similarity scores comparing current SEC filings to previous filings to identify significant changes in disclosures and risk factors. Provide either `symbol` or `cik`: `symbol` is required when `cik` is omitted, and `cik` is required when `symbol` is omitted. `freq` is optional.

At least one of symbol or cik is required; both are accepted.

### Example Usage

<!-- UsageSnippet language="go" operationID="getFilingsSimilarityIndex" method="get" path="/v1/filings/similarity-index" example="default" -->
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

    res, err := s.Filings.GetSimilarityIndex(ctx, financedev.Pointer("MSFT"), nil, components.ReportingFrequencyQuarterly.ToPointer())
    if err != nil {
        log.Fatal(err)
    }
    if res.FilingsSimilarityIndexResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                 | Type                                                                                                      | Required                                                                                                  | Description                                                                                               | Example                                                                                                   |
| --------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                     | [context.Context](https://pkg.go.dev/context#Context)                                                     | :heavy_check_mark:                                                                                        | The context to use for the request.                                                                       |                                                                                                           |
| `symbol`                                                                                                  | `*string`                                                                                                 | :heavy_minus_sign:                                                                                        | Stock symbol, such as AAPL. Use it to narrow results to one company. Required when `cik` is not provided. | MSFT                                                                                                      |
| `cik`                                                                                                     | `*string`                                                                                                 | :heavy_minus_sign:                                                                                        | Central Index Key. Required when `symbol` is not provided.                                                |                                                                                                           |
| `freq`                                                                                                    | [*components.ReportingFrequency](../../models/components/reportingfrequency.md)                           | :heavy_minus_sign:                                                                                        | Reporting frequency filter. Use annual or quarterly when you want only one reporting cadence.             | quarterly                                                                                                 |
| `opts`                                                                                                    | [][operations.Option](../../models/operations/option.md)                                                  | :heavy_minus_sign:                                                                                        | The options for this request.                                                                             |                                                                                                           |

### Response

**[*operations.GetFilingsSimilarityIndexResponse](../../models/operations/getfilingssimilarityindexresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |