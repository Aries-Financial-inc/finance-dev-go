# TechnicalAnalysis

## Overview

### Available Operations

* [GetIndicator](#getindicator) - Get Technical Indicator Data
* [GetPatterns](#getpatterns) - Get Technical Patterns
* [GetSupportResistance](#getsupportresistance) - Get Support & Resistance Levels
* [GetAggregateIndicators](#getaggregateindicators) - Get Aggregate Technical Indicators

## GetIndicator

Retrieve calculated technical indicator values including SMA, EMA, RSI, MACD, Bollinger Bands, and other charting indicators.

If `from` or `to` cannot be parsed as a signed 64-bit integer, returns 400 Bad Request with error code `INVALID_PARAMETER` and message `invalid from parameter` or `invalid to parameter`. Invalid indicator requests rejected by the data provider return 400 Bad Request with error code `BAD_REQUEST`; the message includes provider error details when suitable for public responses, otherwise `Invalid request parameters.`.

### Example Usage

<!-- UsageSnippet language="go" operationID="getTechnicalIndicator" method="get" path="/v1/indicator" example="default" -->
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

    res, err := s.TechnicalAnalysis.GetIndicator(ctx, operations.GetTechnicalIndicatorRequest{
        Symbol: "<value>",
        Resolution: components.BarResolutionThirty,
        Indicator: components.TechnicalIndicatorTypeRsi,
        From: 714124,
        To: 669868,
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.TechnicalIndicatorResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                          | Type                                                                                               | Required                                                                                           | Description                                                                                        |
| -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                              | :heavy_check_mark:                                                                                 | The context to use for the request.                                                                |
| `request`                                                                                          | [operations.GetTechnicalIndicatorRequest](../../models/operations/gettechnicalindicatorrequest.md) | :heavy_check_mark:                                                                                 | The request object to use for the request.                                                         |
| `opts`                                                                                             | [][operations.Option](../../models/operations/option.md)                                           | :heavy_minus_sign:                                                                                 | The options for this request.                                                                      |

### Response

**[*operations.GetTechnicalIndicatorResponse](../../models/operations/gettechnicalindicatorresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetPatterns

Retrieve identified technical chart patterns including head and shoulders, double tops/bottoms, triangles, and other price formation signals.

### Example Usage

<!-- UsageSnippet language="go" operationID="getTechnicalPatterns" method="get" path="/v1/scan/pattern" example="default" -->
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

    res, err := s.TechnicalAnalysis.GetPatterns(ctx, "AAPL", components.BarResolutionM)
    if err != nil {
        log.Fatal(err)
    }
    if res.TechnicalPatternsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                            | Type                                                                                                                                                                                                 | Required                                                                                                                                                                                             | Description                                                                                                                                                                                          | Example                                                                                                                                                                                              |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                | :heavy_check_mark:                                                                                                                                                                                   | The context to use for the request.                                                                                                                                                                  |                                                                                                                                                                                                      |
| `symbol`                                                                                                                                                                                             | `string`                                                                                                                                                                                             | :heavy_check_mark:                                                                                                                                                                                   | Stock ticker to query. Send the plain uppercase symbol exactly as you'd type it on a brokerage screen, e.g. `AAPL`, `MSFT`, `TSLA`.                                                                  | AAPL                                                                                                                                                                                                 |
| `resolution`                                                                                                                                                                                         | [components.BarResolution](../../models/components/barresolution.md)                                                                                                                                 | :heavy_check_mark:                                                                                                                                                                                   | How long each bar covers. Supported values are minutes (`1`, `5`, `15`, `30`, `60`) or daily/weekly/monthly (`D`, `W`, `M`). Other values return 400 Bad Request with error code `VALIDATION_ERROR`. |                                                                                                                                                                                                      |
| `opts`                                                                                                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                                                                                                             | :heavy_minus_sign:                                                                                                                                                                                   | The options for this request.                                                                                                                                                                        |                                                                                                                                                                                                      |

### Response

**[*operations.GetTechnicalPatternsResponse](../../models/operations/gettechnicalpatternsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetSupportResistance

Retrieve calculated support and resistance price levels based on historical price action for identifying key trading zones.

### Example Usage

<!-- UsageSnippet language="go" operationID="getSupportResistanceLevels" method="get" path="/v1/scan/support-resistance" example="default" -->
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

    res, err := s.TechnicalAnalysis.GetSupportResistance(ctx, "AAPL", components.BarResolutionFifteen)
    if err != nil {
        log.Fatal(err)
    }
    if res.SupportResistanceLevelsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                            | Type                                                                                                                                                                                                 | Required                                                                                                                                                                                             | Description                                                                                                                                                                                          | Example                                                                                                                                                                                              |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                | :heavy_check_mark:                                                                                                                                                                                   | The context to use for the request.                                                                                                                                                                  |                                                                                                                                                                                                      |
| `symbol`                                                                                                                                                                                             | `string`                                                                                                                                                                                             | :heavy_check_mark:                                                                                                                                                                                   | Stock ticker to query. Send the plain uppercase symbol exactly as you'd type it on a brokerage screen, e.g. `AAPL`, `MSFT`, `TSLA`.                                                                  | AAPL                                                                                                                                                                                                 |
| `resolution`                                                                                                                                                                                         | [components.BarResolution](../../models/components/barresolution.md)                                                                                                                                 | :heavy_check_mark:                                                                                                                                                                                   | How long each bar covers. Supported values are minutes (`1`, `5`, `15`, `30`, `60`) or daily/weekly/monthly (`D`, `W`, `M`). Other values return 400 Bad Request with error code `VALIDATION_ERROR`. |                                                                                                                                                                                                      |
| `opts`                                                                                                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                                                                                                             | :heavy_minus_sign:                                                                                                                                                                                   | The options for this request.                                                                                                                                                                        |                                                                                                                                                                                                      |

### Response

**[*operations.GetSupportResistanceLevelsResponse](../../models/operations/getsupportresistancelevelsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetAggregateIndicators

Retrieve aggregate technical indicator signals combining moving averages, oscillators, and momentum indicators for overall buy/sell recommendations.

### Example Usage

<!-- UsageSnippet language="go" operationID="getAggregateTechnicalIndicators" method="get" path="/v1/scan/technical-indicator" example="default" -->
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

    res, err := s.TechnicalAnalysis.GetAggregateIndicators(ctx, "AAPL", components.BarResolutionD)
    if err != nil {
        log.Fatal(err)
    }
    if res.AggregateTechnicalIndicatorsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                            | Type                                                                                                                                                                                                 | Required                                                                                                                                                                                             | Description                                                                                                                                                                                          | Example                                                                                                                                                                                              |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                | :heavy_check_mark:                                                                                                                                                                                   | The context to use for the request.                                                                                                                                                                  |                                                                                                                                                                                                      |
| `symbol`                                                                                                                                                                                             | `string`                                                                                                                                                                                             | :heavy_check_mark:                                                                                                                                                                                   | Stock ticker to query. Send the plain uppercase symbol exactly as you'd type it on a brokerage screen, e.g. `AAPL`, `MSFT`, `TSLA`.                                                                  | AAPL                                                                                                                                                                                                 |
| `resolution`                                                                                                                                                                                         | [components.BarResolution](../../models/components/barresolution.md)                                                                                                                                 | :heavy_check_mark:                                                                                                                                                                                   | How long each bar covers. Supported values are minutes (`1`, `5`, `15`, `30`, `60`) or daily/weekly/monthly (`D`, `W`, `M`). Other values return 400 Bad Request with error code `VALIDATION_ERROR`. |                                                                                                                                                                                                      |
| `opts`                                                                                                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                                                                                                             | :heavy_minus_sign:                                                                                                                                                                                   | The options for this request.                                                                                                                                                                        |                                                                                                                                                                                                      |

### Response

**[*operations.GetAggregateTechnicalIndicatorsResponse](../../models/operations/getaggregatetechnicalindicatorsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |