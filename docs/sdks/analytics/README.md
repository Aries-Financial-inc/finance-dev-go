# Analytics

## Overview

### Available Operations

* [GetInsights](#getinsights) - Get Analyst Insights
* [GetMarketBreadth](#getmarketbreadth) - Get Market Breadth
* [GetNetInflow](#getnetinflow) - Get Net Inflow
* [GetRatings](#getratings) - Get Analyst Ratings
* [GetSectorTickers](#getsectortickers) - Get Sector Tickers
* [GetSectorWiseChange](#getsectorwisechange) - Get Sector-wise Change
* [GetTopGainers](#gettopgainers) - Get Top Gaining Stocks
* [GetTopLosers](#gettoplosers) - Get Top Losing Stocks
* [GetTopActive](#gettopactive) - Get Most Active Stocks
* [GetOptionsEtfsTopVolume](#getoptionsetfstopvolume) - Get Top ETF Options by Volume
* [GetOptionsStocksTopGainers](#getoptionsstockstopgainers) - Get Top Stock Options by Gains
* [GetTopVolumeOptions](#gettopvolumeoptions) - Get Top Stock Options by Volume
* [ScreenStocks](#screenstocks) - Stock Screener

## GetInsights

Retrieve analyst insights and research data. All query parameters are optional. Supports pagination and filtering by symbols, analyst, ratingId, and firm.

### Example Usage

<!-- UsageSnippet language="go" operationID="getAnalystInsights" method="get" path="/v1/analytics/insights" -->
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

    res, err := s.Analytics.GetInsights(ctx, operations.GetAnalystInsightsRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.AnalystInsightsResponse != nil {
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

| Parameter                                                                                    | Type                                                                                         | Required                                                                                     | Description                                                                                  |
| -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `ctx`                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                        | :heavy_check_mark:                                                                           | The context to use for the request.                                                          |
| `request`                                                                                    | [operations.GetAnalystInsightsRequest](../../models/operations/getanalystinsightsrequest.md) | :heavy_check_mark:                                                                           | The request object to use for the request.                                                   |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.GetAnalystInsightsResponse](../../models/operations/getanalystinsightsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetMarketBreadth

Retrieve market breadth data showing advancers vs decliners

### Example Usage

<!-- UsageSnippet language="go" operationID="getMarketBreadth" method="get" path="/v1/analytics/market-breadth" -->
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

    res, err := s.Analytics.GetMarketBreadth(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.MarketBreadthResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.GetMarketBreadthResponse](../../models/operations/getmarketbreadthresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetNetInflow

Retrieve net inflow data for NASDAQ and NYSE

### Example Usage

<!-- UsageSnippet language="go" operationID="getNetInflow" method="get" path="/v1/analytics/net-inflow" -->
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

    res, err := s.Analytics.GetNetInflow(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.NetInflowResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.GetNetInflowResponse](../../models/operations/getnetinflowresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetRatings

Retrieve analyst ratings for stocks. All query parameters are optional.

### Example Usage

<!-- UsageSnippet language="go" operationID="getRatings" method="get" path="/v1/analytics/ratings" -->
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

    res, err := s.Analytics.GetRatings(ctx, operations.GetRatingsRequest{
        Tickers: financedev.Pointer("AAPL,GOOGL"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.GetRatingsResponse != nil {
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

| Parameter                                                                    | Type                                                                         | Required                                                                     | Description                                                                  |
| ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| `ctx`                                                                        | [context.Context](https://pkg.go.dev/context#Context)                        | :heavy_check_mark:                                                           | The context to use for the request.                                          |
| `request`                                                                    | [operations.GetRatingsRequest](../../models/operations/getratingsrequest.md) | :heavy_check_mark:                                                           | The request object to use for the request.                                   |
| `opts`                                                                       | [][operations.Option](../../models/operations/option.md)                     | :heavy_minus_sign:                                                           | The options for this request.                                                |

### Response

**[*operations.GetRatingsResponse](../../models/operations/getratingsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetSectorTickers

Retrieves all stock symbols within a specified sector, sorted by trading volume.

### Example Usage

<!-- UsageSnippet language="go" operationID="getSectorTickers" method="get" path="/v1/equity/sector-tickers" -->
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

    res, err := s.Analytics.GetSectorTickers(ctx, operations.SectorTechnology)
    if err != nil {
        log.Fatal(err)
    }
    if res.SymbolDetails != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Type                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Required                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Example                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | The context to use for the request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `sector`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | [operations.Sector](../../models/operations/sector.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Which industry sector to list tickers for. Use the exact uppercase value (including spaces) — these match the values returned by [GET /v1/equity/sector-wise-change](/api-reference/analytics/equity-sector-wise-change).<br/>- `TECHNOLOGY` — software, hardware, semiconductors<br/>- `HEALTHCARE` — pharma, biotech, medical devices, providers<br/>- `FINANCIAL SERVICES` — banks, insurance, asset managers<br/>- `CONSUMER CYCLICAL` — discretionary spending (autos, retail, travel)<br/>- `CONSUMER DEFENSIVE` — staples (food, household goods, drugstores)<br/>- `INDUSTRIALS` — manufacturing, transport, defense, machinery<br/>- `ENERGY` — oil & gas, renewable energy<br/>- `UTILITIES` — power, water, gas distribution<br/>- `BASIC MATERIALS` — mining, chemicals, paper, metals<br/>- `COMMUNICATION SERVICES` — telecom, media, internet platforms<br/>- `REAL ESTATE` — REITs and real-estate operators<br/>- `OTHER` — uncategorized<br/>- `NONE` — no sector classification | TECHNOLOGY                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `opts`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | :heavy_minus_sign:                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | The options for this request.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |

### Response

**[*operations.GetSectorTickersResponse](../../models/operations/getsectortickersresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetSectorWiseChange

Retrieves the average percentage change for all available sectors, sorted by change. Use limit=all to return all sectors.

### Example Usage

<!-- UsageSnippet language="go" operationID="getSectorWiseChange" method="get" path="/v1/equity/sector-wise-change" -->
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

    res, err := s.Analytics.GetSectorWiseChange(ctx, financedev.Pointer("15"), financedev.Pointer("15"))
    if err != nil {
        log.Fatal(err)
    }
    if res.SectorAvgChanges != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                       | Type                                                                                                                                                                                            | Required                                                                                                                                                                                        | Description                                                                                                                                                                                     | Example                                                                                                                                                                                         |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                           | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                           | :heavy_check_mark:                                                                                                                                                                              | The context to use for the request.                                                                                                                                                             |                                                                                                                                                                                                 |
| `limit`                                                                                                                                                                                         | `*string`                                                                                                                                                                                       | :heavy_minus_sign:                                                                                                                                                                              | Maximum number of sectors to return. Two formats are accepted:<br/>- An integer like `5`, `10`, `15` to cap the list (default `15`).<br/>- The literal string `all` to return every sector with no cap. | 15                                                                                                                                                                                              |
| `size`                                                                                                                                                                                          | `*string`                                                                                                                                                                                       | :heavy_minus_sign:                                                                                                                                                                              | Alias for limit. Ignored when limit is supplied.                                                                                                                                                | 15                                                                                                                                                                                              |
| `opts`                                                                                                                                                                                          | [][operations.Option](../../models/operations/option.md)                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                              | The options for this request.                                                                                                                                                                   |                                                                                                                                                                                                 |

### Response

**[*operations.GetSectorWiseChangeResponse](../../models/operations/getsectorwisechangeresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetTopGainers

Retrieves stocks with the highest positive percentage changes, sorted by change percentage in descending order.

### Example Usage

<!-- UsageSnippet language="go" operationID="getTopGainers" method="get" path="/v1/equity/top-gainers" -->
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

    res, err := s.Analytics.GetTopGainers(ctx, financedev.Pointer[int64](10), financedev.Pointer[int64](10))
    if err != nil {
        log.Fatal(err)
    }
    if res.SymbolDetails != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                    | Type                                                                                                                                         | Required                                                                                                                                     | Description                                                                                                                                  |
| -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                        | :heavy_check_mark:                                                                                                                           | The context to use for the request.                                                                                                          |
| `limit`                                                                                                                                      | `*int64`                                                                                                                                     | :heavy_minus_sign:                                                                                                                           | Maximum number of results to return. Use smaller values for UI pages and larger values for exports within API limits. (optional, default 10) |
| `size`                                                                                                                                       | `*int64`                                                                                                                                     | :heavy_minus_sign:                                                                                                                           | Alias for limit. Ignored when limit is supplied.                                                                                             |
| `opts`                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                     | :heavy_minus_sign:                                                                                                                           | The options for this request.                                                                                                                |

### Response

**[*operations.GetTopGainersResponse](../../models/operations/gettopgainersresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetTopLosers

Retrieves stocks with the largest negative percentage changes, sorted by change percentage in ascending order.

### Example Usage

<!-- UsageSnippet language="go" operationID="getTopLosers" method="get" path="/v1/equity/top-losers" -->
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

    res, err := s.Analytics.GetTopLosers(ctx, financedev.Pointer[int64](10), financedev.Pointer[int64](10))
    if err != nil {
        log.Fatal(err)
    }
    if res.SymbolDetails != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                    | Type                                                                                                                                         | Required                                                                                                                                     | Description                                                                                                                                  |
| -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                        | :heavy_check_mark:                                                                                                                           | The context to use for the request.                                                                                                          |
| `limit`                                                                                                                                      | `*int64`                                                                                                                                     | :heavy_minus_sign:                                                                                                                           | Maximum number of results to return. Use smaller values for UI pages and larger values for exports within API limits. (optional, default 10) |
| `size`                                                                                                                                       | `*int64`                                                                                                                                     | :heavy_minus_sign:                                                                                                                           | Alias for limit. Ignored when limit is supplied.                                                                                             |
| `opts`                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                     | :heavy_minus_sign:                                                                                                                           | The options for this request.                                                                                                                |

### Response

**[*operations.GetTopLosersResponse](../../models/operations/gettoplosersresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetTopActive

Retrieves stocks sorted by trading volume in descending order.

### Example Usage

<!-- UsageSnippet language="go" operationID="getTopMostActive" method="get" path="/v1/equity/top-most-active" -->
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

    res, err := s.Analytics.GetTopActive(ctx, financedev.Pointer[int64](10), financedev.Pointer[int64](10))
    if err != nil {
        log.Fatal(err)
    }
    if res.SymbolDetails != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                    | Type                                                                                                                                         | Required                                                                                                                                     | Description                                                                                                                                  |
| -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                        | :heavy_check_mark:                                                                                                                           | The context to use for the request.                                                                                                          |
| `limit`                                                                                                                                      | `*int64`                                                                                                                                     | :heavy_minus_sign:                                                                                                                           | Maximum number of results to return. Use smaller values for UI pages and larger values for exports within API limits. (optional, default 10) |
| `size`                                                                                                                                       | `*int64`                                                                                                                                     | :heavy_minus_sign:                                                                                                                           | Alias for limit. Ignored when limit is supplied.                                                                                             |
| `opts`                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                     | :heavy_minus_sign:                                                                                                                           | The options for this request.                                                                                                                |

### Response

**[*operations.GetTopMostActiveResponse](../../models/operations/gettopmostactiveresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetOptionsEtfsTopVolume

Retrieve ETF options with the highest trading volume showing the most actively traded contracts across all ETFs.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOptionsETFsTopVolume" method="get" path="/v1/options/etfs/top-volume" -->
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

    res, err := s.Analytics.GetOptionsEtfsTopVolume(ctx, financedev.Pointer[int64](10))
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionsScreenerItems != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                    | Type                                                                                                                                         | Required                                                                                                                                     | Description                                                                                                                                  |
| -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                        | :heavy_check_mark:                                                                                                                           | The context to use for the request.                                                                                                          |
| `size`                                                                                                                                       | `*int64`                                                                                                                                     | :heavy_minus_sign:                                                                                                                           | Maximum number of results to return. Use smaller values for UI pages and larger values for exports within API limits. (optional, default 10) |
| `opts`                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                     | :heavy_minus_sign:                                                                                                                           | The options for this request.                                                                                                                |

### Response

**[*operations.GetOptionsETFsTopVolumeResponse](../../models/operations/getoptionsetfstopvolumeresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetOptionsStocksTopGainers

Retrieve stock options with the largest percentage gains showing the best performing options contracts.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOptionsStocksTopGainers" method="get" path="/v1/options/stocks/top-gainers" -->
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

    res, err := s.Analytics.GetOptionsStocksTopGainers(ctx, financedev.Pointer[int64](10))
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionsScreenerItems != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                    | Type                                                                                                                                         | Required                                                                                                                                     | Description                                                                                                                                  |
| -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                        | :heavy_check_mark:                                                                                                                           | The context to use for the request.                                                                                                          |
| `size`                                                                                                                                       | `*int64`                                                                                                                                     | :heavy_minus_sign:                                                                                                                           | Maximum number of results to return. Use smaller values for UI pages and larger values for exports within API limits. (optional, default 10) |
| `opts`                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                     | :heavy_minus_sign:                                                                                                                           | The options for this request.                                                                                                                |

### Response

**[*operations.GetOptionsStocksTopGainersResponse](../../models/operations/getoptionsstockstopgainersresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetTopVolumeOptions

Retrieve stock options with the highest trading volume identifying the most actively traded equity options contracts.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOptionsStocksTopVolume" method="get" path="/v1/options/stocks/top-volume" -->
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

    res, err := s.Analytics.GetTopVolumeOptions(ctx, financedev.Pointer[int64](10))
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionsScreenerItems != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                    | Type                                                                                                                                         | Required                                                                                                                                     | Description                                                                                                                                  |
| -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                        | :heavy_check_mark:                                                                                                                           | The context to use for the request.                                                                                                          |
| `size`                                                                                                                                       | `*int64`                                                                                                                                     | :heavy_minus_sign:                                                                                                                           | Maximum number of results to return. Use smaller values for UI pages and larger values for exports within API limits. (optional, default 10) |
| `opts`                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                     | :heavy_minus_sign:                                                                                                                           | The options for this request.                                                                                                                |

### Response

**[*operations.GetOptionsStocksTopVolumeResponse](../../models/operations/getoptionsstockstopvolumeresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## ScreenStocks

Screen securities by sending a JSON body with operator and clauses (and optional groups). At least one clause or group is required. Query params: page_size, order_column, order_direction, primary_only. **Required scope:** analytics:information

### Example Usage: flat

<!-- UsageSnippet language="go" operationID="stockScreener" method="post" path="/v1/stock/screener" example="flat" -->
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

    res, err := s.Analytics.ScreenStocks(ctx, operations.StockScreenerRequest{
        OrderDirection: components.SortOrderEnumAsc.ToPointer(),
        Body: components.CreateStockScreenerRequestUnionStockScreenerRequest1(
            components.StockScreenerRequest1{
                Clauses: []components.ScreenClause{},
                Operator: components.StockScreenerRequestOperator1And,
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockScreenerResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="stockScreener" method="post" path="/v1/stock/screener" example="flat_message" -->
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

    res, err := s.Analytics.ScreenStocks(ctx, operations.StockScreenerRequest{
        OrderDirection: components.SortOrderEnumAsc.ToPointer(),
        Body: components.CreateStockScreenerRequestUnionStockScreenerRequest1(
            components.StockScreenerRequest1{
                Clauses: []components.ScreenClause{},
                Operator: components.StockScreenerRequestOperator1And,
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockScreenerResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_string

<!-- UsageSnippet language="go" operationID="stockScreener" method="post" path="/v1/stock/screener" example="flat_string" -->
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

    res, err := s.Analytics.ScreenStocks(ctx, operations.StockScreenerRequest{
        OrderDirection: components.SortOrderEnumAsc.ToPointer(),
        Body: components.CreateStockScreenerRequestUnionStockScreenerRequest1(
            components.StockScreenerRequest1{
                Clauses: []components.ScreenClause{},
                Operator: components.StockScreenerRequestOperator1And,
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockScreenerResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="stockScreener" method="post" path="/v1/stock/screener" example="flat_with_codes" -->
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

    res, err := s.Analytics.ScreenStocks(ctx, operations.StockScreenerRequest{
        OrderDirection: components.SortOrderEnumAsc.ToPointer(),
        Body: components.CreateStockScreenerRequestUnionStockScreenerRequest2(
            components.StockScreenerRequest2{
                Groups: []components.ScreenGroup{},
                Operator: components.StockScreenerRequestOperator2Not,
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockScreenerResponse != nil {
        // handle response
    }
}
```
### Example Usage: marketCapAndPE

<!-- UsageSnippet language="go" operationID="stockScreener" method="post" path="/v1/stock/screener" example="marketCapAndPE" -->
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

    res, err := s.Analytics.ScreenStocks(ctx, operations.StockScreenerRequest{
        OrderDirection: components.SortOrderEnumAsc.ToPointer(),
        Body: components.CreateStockScreenerRequestUnionStockScreenerRequest1(
            components.StockScreenerRequest1{
                Clauses: []components.ScreenClause{
                    components.ScreenClause{
                        Field: financedev.Pointer("marketcap"),
                        Operator: components.ScreenClauseOperatorGte.ToPointer(),
                        Value: financedev.Pointer("1000000000"),
                    },
                    components.ScreenClause{
                        Field: financedev.Pointer("pricetoearnings"),
                        Operator: components.ScreenClauseOperatorGte.ToPointer(),
                        Value: financedev.Pointer("5"),
                    },
                    components.ScreenClause{
                        Field: financedev.Pointer("pricetoearnings"),
                        Operator: components.ScreenClauseOperatorLte.ToPointer(),
                        Value: financedev.Pointer("25"),
                    },
                },
                Operator: components.StockScreenerRequestOperator1And,
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockScreenerResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested

<!-- UsageSnippet language="go" operationID="stockScreener" method="post" path="/v1/stock/screener" example="nested" -->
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

    res, err := s.Analytics.ScreenStocks(ctx, operations.StockScreenerRequest{
        OrderDirection: components.SortOrderEnumAsc.ToPointer(),
        Body: components.CreateStockScreenerRequestUnionStockScreenerRequest2(
            components.StockScreenerRequest2{
                Groups: []components.ScreenGroup{},
                Operator: components.StockScreenerRequestOperator2Not,
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockScreenerResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_bad_request

<!-- UsageSnippet language="go" operationID="stockScreener" method="post" path="/v1/stock/screener" example="nested_bad_request" -->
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

    res, err := s.Analytics.ScreenStocks(ctx, operations.StockScreenerRequest{
        OrderDirection: components.SortOrderEnumAsc.ToPointer(),
        Body: components.CreateStockScreenerRequestUnionStockScreenerRequest2(
            components.StockScreenerRequest2{
                Groups: []components.ScreenGroup{},
                Operator: components.StockScreenerRequestOperator2Not,
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockScreenerResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="stockScreener" method="post" path="/v1/stock/screener" example="nested_error_object" -->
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

    res, err := s.Analytics.ScreenStocks(ctx, operations.StockScreenerRequest{
        OrderDirection: components.SortOrderEnumAsc.ToPointer(),
        Body: components.CreateStockScreenerRequestUnionStockScreenerRequest2(
            components.StockScreenerRequest2{
                Groups: []components.ScreenGroup{},
                Operator: components.StockScreenerRequestOperator2Not,
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockScreenerResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_shared_http_error

<!-- UsageSnippet language="go" operationID="stockScreener" method="post" path="/v1/stock/screener" example="nested_shared_http_error" -->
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

    res, err := s.Analytics.ScreenStocks(ctx, operations.StockScreenerRequest{
        OrderDirection: components.SortOrderEnumAsc.ToPointer(),
        Body: components.CreateStockScreenerRequestUnionStockScreenerRequest2(
            components.StockScreenerRequest2{
                Groups: []components.ScreenGroup{},
                Operator: components.StockScreenerRequestOperator2Not,
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockScreenerResponse != nil {
        // handle response
    }
}
```
### Example Usage: roeAndEps

<!-- UsageSnippet language="go" operationID="stockScreener" method="post" path="/v1/stock/screener" example="roeAndEps" -->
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

    res, err := s.Analytics.ScreenStocks(ctx, operations.StockScreenerRequest{
        OrderDirection: components.SortOrderEnumAsc.ToPointer(),
        Body: components.CreateStockScreenerRequestUnionStockScreenerRequest1(
            components.StockScreenerRequest1{
                Clauses: []components.ScreenClause{
                    components.ScreenClause{
                        Field: financedev.Pointer("roe"),
                        Operator: components.ScreenClauseOperatorGte.ToPointer(),
                        Value: financedev.Pointer("0.15"),
                    },
                    components.ScreenClause{
                        Field: financedev.Pointer("dilutedeps"),
                        Operator: components.ScreenClauseOperatorGte.ToPointer(),
                        Value: financedev.Pointer("1"),
                    },
                },
                Operator: components.StockScreenerRequestOperator1And,
            },
        ),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockScreenerResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `request`                                                                          | [operations.StockScreenerRequest](../../models/operations/stockscreenerrequest.md) | :heavy_check_mark:                                                                 | The request object to use for the request.                                         |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.StockScreenerResponse](../../models/operations/stockscreenerresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |