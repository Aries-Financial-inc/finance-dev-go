# Etf

## Overview

### Available Operations

* [GetCountryAllocation](#getcountryallocation) - Get ETF Country Allocation
* [GetHoldings](#getholdings) - Get ETF Holdings
* [GetProfile](#getprofile) - Get ETF Profile
* [GetSectorAllocation](#getsectorallocation) - Get ETF Sector Allocation

## GetCountryAllocation

Retrieve ETF geographic allocation showing percentage exposure to different countries and regions for assessing international diversification.

### Example Usage

<!-- UsageSnippet language="go" operationID="getEtfCountryAllocation" method="get" path="/v1/etf/country" example="default" -->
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

    res, err := s.Etf.GetCountryAllocation(ctx, "<value>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.EtfCountryAllocationResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                     | Type                                                                                                                                                                                          | Required                                                                                                                                                                                      | Description                                                                                                                                                                                   |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                         | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                            | The context to use for the request.                                                                                                                                                           |
| `symbol`                                                                                                                                                                                      | `string`                                                                                                                                                                                      | :heavy_check_mark:                                                                                                                                                                            | ETF ticker to query. Send the plain uppercase symbol, e.g. `SPY`, `QQQ`, `IWM`.                                                                                                               |
| `isin`                                                                                                                                                                                        | `*string`                                                                                                                                                                                     | :heavy_minus_sign:                                                                                                                                                                            | ISIN identifier — the 12-character International Securities Identification Number for the instrument (e.g. `US0378331005` for Apple). Provide this instead of `symbol` when you have an ISIN. |
| `opts`                                                                                                                                                                                        | [][operations.Option](../../models/operations/option.md)                                                                                                                                      | :heavy_minus_sign:                                                                                                                                                                            | The options for this request.                                                                                                                                                                 |

### Response

**[*operations.GetEtfCountryAllocationResponse](../../models/operations/getetfcountryallocationresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetHoldings

Retrieve detailed ETF holdings showing constituent securities, allocation percentages, share quantities, and market values.

If `skip` cannot be parsed as a signed 64-bit integer, returns 400 Bad Request with error code `INVALID_PARAMETER` and message `invalid skip parameter`.

### Example Usage

<!-- UsageSnippet language="go" operationID="getEtfHoldings" method="get" path="/v1/etf/holdings" example="default" -->
```go
package main

import(
	"context"
	"os"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/types"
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

    res, err := s.Etf.GetHoldings(ctx, nil, nil, nil, types.MustNewDateFromString("2024-12-01"))
    if err != nil {
        log.Fatal(err)
    }
    if res.EtfHoldingsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                     | Type                                                                                                                                                                                          | Required                                                                                                                                                                                      | Description                                                                                                                                                                                   | Example                                                                                                                                                                                       |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                         | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                            | The context to use for the request.                                                                                                                                                           |                                                                                                                                                                                               |
| `symbol`                                                                                                                                                                                      | `*string`                                                                                                                                                                                     | :heavy_minus_sign:                                                                                                                                                                            | ETF ticker to filter by. Send the plain uppercase symbol (e.g. `SPY`). Provide either `symbol` or `isin`.                                                                                     |                                                                                                                                                                                               |
| `isin`                                                                                                                                                                                        | `*string`                                                                                                                                                                                     | :heavy_minus_sign:                                                                                                                                                                            | ISIN identifier — the 12-character International Securities Identification Number for the instrument (e.g. `US0378331005` for Apple). Provide this instead of `symbol` when you have an ISIN. |                                                                                                                                                                                               |
| `skip`                                                                                                                                                                                        | `*int64`                                                                                                                                                                                      | :heavy_minus_sign:                                                                                                                                                                            | (Optional) Number of records to skip for pagination                                                                                                                                           |                                                                                                                                                                                               |
| `date`                                                                                                                                                                                        | [*types.Date](../../types/date.md)                                                                                                                                                            | :heavy_minus_sign:                                                                                                                                                                            | (Optional) Date for historical holdings (YYYY-MM-DD)                                                                                                                                          | 2024-12-01                                                                                                                                                                                    |
| `opts`                                                                                                                                                                                        | [][operations.Option](../../models/operations/option.md)                                                                                                                                      | :heavy_minus_sign:                                                                                                                                                                            | The options for this request.                                                                                                                                                                 |                                                                                                                                                                                               |

### Response

**[*operations.GetEtfHoldingsResponse](../../models/operations/getetfholdingsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetProfile

Retrieve comprehensive ETF information including fund name, description, expense ratio, assets under management, and tracking methodology.

### Example Usage

<!-- UsageSnippet language="go" operationID="getEtfProfile" method="get" path="/v1/etf/profile" example="default" -->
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

    res, err := s.Etf.GetProfile(ctx, "SPY", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.EtfProfileResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                     | Type                                                                                                                                                                                          | Required                                                                                                                                                                                      | Description                                                                                                                                                                                   | Example                                                                                                                                                                                       |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                         | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                            | The context to use for the request.                                                                                                                                                           |                                                                                                                                                                                               |
| `symbol`                                                                                                                                                                                      | `string`                                                                                                                                                                                      | :heavy_check_mark:                                                                                                                                                                            | ETF ticker symbol (e.g. SPY, QQQ, VTI)                                                                                                                                                        | SPY                                                                                                                                                                                           |
| `isin`                                                                                                                                                                                        | `*string`                                                                                                                                                                                     | :heavy_minus_sign:                                                                                                                                                                            | ISIN identifier — the 12-character International Securities Identification Number for the instrument (e.g. `US0378331005` for Apple). Provide this instead of `symbol` when you have an ISIN. |                                                                                                                                                                                               |
| `opts`                                                                                                                                                                                        | [][operations.Option](../../models/operations/option.md)                                                                                                                                      | :heavy_minus_sign:                                                                                                                                                                            | The options for this request.                                                                                                                                                                 |                                                                                                                                                                                               |

### Response

**[*operations.GetEtfProfileResponse](../../models/operations/getetfprofileresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetSectorAllocation

Retrieve ETF sector allocation breakdown showing percentage exposure to different industries such as technology, healthcare, and financials.

### Example Usage

<!-- UsageSnippet language="go" operationID="getEtfSectorAllocation" method="get" path="/v1/etf/sector" example="default" -->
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

    res, err := s.Etf.GetSectorAllocation(ctx, "<value>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.EtfSectorAllocationResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                     | Type                                                                                                                                                                                          | Required                                                                                                                                                                                      | Description                                                                                                                                                                                   |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                         | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                            | The context to use for the request.                                                                                                                                                           |
| `symbol`                                                                                                                                                                                      | `string`                                                                                                                                                                                      | :heavy_check_mark:                                                                                                                                                                            | ETF ticker to query. Send the plain uppercase symbol, e.g. `SPY`, `QQQ`, `IWM`.                                                                                                               |
| `isin`                                                                                                                                                                                        | `*string`                                                                                                                                                                                     | :heavy_minus_sign:                                                                                                                                                                            | ISIN identifier — the 12-character International Securities Identification Number for the instrument (e.g. `US0378331005` for Apple). Provide this instead of `symbol` when you have an ISIN. |
| `opts`                                                                                                                                                                                        | [][operations.Option](../../models/operations/option.md)                                                                                                                                      | :heavy_minus_sign:                                                                                                                                                                            | The options for this request.                                                                                                                                                                 |

### Response

**[*operations.GetEtfSectorAllocationResponse](../../models/operations/getetfsectorallocationresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |