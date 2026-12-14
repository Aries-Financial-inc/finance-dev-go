# Economy

## Overview

### Available Operations

* [GetInflation](#getinflation) - Get Latest Inflation Data
* [GetInflationExpectations](#getinflationexpectations) - Get Latest Inflation Expectations
* [GetTreasuryYields](#gettreasuryyields) - Get Latest Treasury Yields

## GetInflation

Retrieve historical Consumer Price Index (CPI) and Personal Consumption Expenditures (PCE) inflation metrics including core inflation rates and spending data with flexible date filtering.

### Example Usage

<!-- UsageSnippet language="go" operationID="getInflation" method="get" path="/v1/economy/inflation" example="success" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/types"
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

    res, err := s.Economy.GetInflation(ctx, operations.GetInflationRequest{
        Date: types.MustNewDateFromString("2024-01-15"),
        Dates: financedev.Pointer("2024-01-15,2024-01-16"),
        DateFrom: types.MustNewDateFromString("2024-01-01"),
        DateTo: types.MustNewDateFromString("2024-01-31"),
        DateAfter: types.MustNewDateFromString("2024-01-01"),
        DateBefore: types.MustNewDateFromString("2024-01-31"),
        Limit: financedev.Pointer[int64](100),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.InflationResponse != nil {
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

| Parameter                                                                        | Type                                                                             | Required                                                                         | Description                                                                      |
| -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| `ctx`                                                                            | [context.Context](https://pkg.go.dev/context#Context)                            | :heavy_check_mark:                                                               | The context to use for the request.                                              |
| `request`                                                                        | [operations.GetInflationRequest](../../models/operations/getinflationrequest.md) | :heavy_check_mark:                                                               | The request object to use for the request.                                       |
| `opts`                                                                           | [][operations.Option](../../models/operations/option.md)                         | :heavy_minus_sign:                                                               | The options for this request.                                                    |

### Response

**[*operations.GetInflationResponse](../../models/operations/getinflationresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetInflationExpectations

Retrieve historical inflation expectations data from financial markets and surveys to gauge future inflation trends with flexible date filtering.

### Example Usage

<!-- UsageSnippet language="go" operationID="getInflationExpectations" method="get" path="/v1/economy/inflation-expectations" example="success" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/types"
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

    res, err := s.Economy.GetInflationExpectations(ctx, operations.GetInflationExpectationsRequest{
        Date: types.MustNewDateFromString("2024-01-15"),
        Dates: financedev.Pointer("2024-01-15,2024-01-16"),
        DateFrom: types.MustNewDateFromString("2024-01-01"),
        DateTo: types.MustNewDateFromString("2024-01-31"),
        DateAfter: types.MustNewDateFromString("2024-01-01"),
        DateBefore: types.MustNewDateFromString("2024-01-31"),
        Limit: financedev.Pointer[int64](100),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.InflationExpectationsResponse != nil {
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

| Parameter                                                                                                | Type                                                                                                     | Required                                                                                                 | Description                                                                                              |
| -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                                    | :heavy_check_mark:                                                                                       | The context to use for the request.                                                                      |
| `request`                                                                                                | [operations.GetInflationExpectationsRequest](../../models/operations/getinflationexpectationsrequest.md) | :heavy_check_mark:                                                                                       | The request object to use for the request.                                                               |
| `opts`                                                                                                   | [][operations.Option](../../models/operations/option.md)                                                 | :heavy_minus_sign:                                                                                       | The options for this request.                                                                            |

### Response

**[*operations.GetInflationExpectationsResponse](../../models/operations/getinflationexpectationsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetTreasuryYields

Retrieve historical U.S. Treasury yields across different maturities including short-term bills and long-term bonds with flexible date filtering.

### Example Usage

<!-- UsageSnippet language="go" operationID="getTreasuryYields" method="get" path="/v1/economy/treasury-yields" example="success" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/types"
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

    res, err := s.Economy.GetTreasuryYields(ctx, operations.GetTreasuryYieldsRequest{
        Date: types.MustNewDateFromString("2024-01-15"),
        Dates: financedev.Pointer("2024-01-15,2024-01-16"),
        DateFrom: types.MustNewDateFromString("2024-01-01"),
        DateTo: types.MustNewDateFromString("2024-01-31"),
        DateAfter: types.MustNewDateFromString("2024-01-01"),
        DateBefore: types.MustNewDateFromString("2024-01-31"),
        Limit: financedev.Pointer[int64](100),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.TreasuryYieldsResponse != nil {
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

| Parameter                                                                                  | Type                                                                                       | Required                                                                                   | Description                                                                                |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| `ctx`                                                                                      | [context.Context](https://pkg.go.dev/context#Context)                                      | :heavy_check_mark:                                                                         | The context to use for the request.                                                        |
| `request`                                                                                  | [operations.GetTreasuryYieldsRequest](../../models/operations/gettreasuryyieldsrequest.md) | :heavy_check_mark:                                                                         | The request object to use for the request.                                                 |
| `opts`                                                                                     | [][operations.Option](../../models/operations/option.md)                                   | :heavy_minus_sign:                                                                         | The options for this request.                                                              |

### Response

**[*operations.GetTreasuryYieldsResponse](../../models/operations/gettreasuryyieldsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |