# Stocks

## Overview

### Available Operations

* [GetAggregates](#getaggregates) - Get Aggregate Bars
* [GetMarketSummary](#getmarketsummary) - Get Daily Market Summary
* [GetLastQuote](#getlastquote) - Get Last Quote (NBBO)
* [GetLastTrade](#getlasttrade) - Get Last Trade
* [GetOpenClose](#getopenclose) - Get Daily Ticker Summary
* [GetPreviousDay](#getpreviousday) - Get Previous Day Bar
* [GetQuotes](#getquotes) - Get Stock Quotes (NBBO)
* [GetSnapshot](#getsnapshot) - Get Full Market Snapshot
* [GetTrades](#gettrades) - Get Stock Trades
* [GetUnifiedSnapshot](#getunifiedsnapshot) - Get Unified Snapshot

## GetAggregates

Get aggregate bars for a stock over a time range with customizable time spans (second, minute, hour, day, week, month, quarter, year).

### Example Usage

<!-- UsageSnippet language="go" operationID="getStockAggregates" method="get" path="/v1/stocks/aggs" -->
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

    res, err := s.Stocks.GetAggregates(ctx, operations.GetStockAggregatesRequest{
        Ticker: "AAPL",
        Multiplier: 1,
        Timespan: operations.TimespanDay,
        From: "2024-01-01",
        To: "2024-01-31",
        Adjusted: financedev.Pointer(true),
        Sort: components.SortOrderEnumAsc.ToPointer(),
        Limit: financedev.Pointer[int64](1000),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockAggregatesResponse != nil {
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
| `request`                                                                                    | [operations.GetStockAggregatesRequest](../../models/operations/getstockaggregatesrequest.md) | :heavy_check_mark:                                                                           | The request object to use for the request.                                                   |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.GetStockAggregatesResponse](../../models/operations/getstockaggregatesresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetMarketSummary

Get the daily open, high, low, and close (OHLC) for the entire market on a specific date.

### Example Usage

<!-- UsageSnippet language="go" operationID="getDailyMarketSummary" method="get" path="/v1/stocks/grouped" -->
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

    res, err := s.Stocks.GetMarketSummary(ctx, types.MustDateFromString("2024-01-15"), financedev.Pointer(true), financedev.Pointer(false))
    if err != nil {
        log.Fatal(err)
    }
    if res.DailyMarketSummaryResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                             | Type                                                                                                                  | Required                                                                                                              | Description                                                                                                           | Example                                                                                                               |
| --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                 | [context.Context](https://pkg.go.dev/context#Context)                                                                 | :heavy_check_mark:                                                                                                    | The context to use for the request.                                                                                   |                                                                                                                       |
| `date`                                                                                                                | [types.Date](../../types/date.md)                                                                                     | :heavy_check_mark:                                                                                                    | Date in YYYY-MM-DD format. Enter the specific calendar date you want to query.                                        | 2024-01-15                                                                                                            |
| `adjusted`                                                                                                            | `*bool`                                                                                                               | :heavy_minus_sign:                                                                                                    | Whether to adjust historical prices for stock splits. Use true for normalized charting and false for raw market data. | true                                                                                                                  |
| `includeOtc`                                                                                                          | `*bool`                                                                                                               | :heavy_minus_sign:                                                                                                    | Whether to include over-the-counter securities. Use true only when your product needs OTC market coverage.            | false                                                                                                                 |
| `opts`                                                                                                                | [][operations.Option](../../models/operations/option.md)                                                              | :heavy_minus_sign:                                                                                                    | The options for this request.                                                                                         |                                                                                                                       |

### Response

**[*operations.GetDailyMarketSummaryResponse](../../models/operations/getdailymarketsummaryresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetLastQuote

Get the most recent NBBO (National Best Bid and Offer) quote for a stock.

### Example Usage

<!-- UsageSnippet language="go" operationID="getStockLastQuote" method="get" path="/v1/stocks/last-quote" -->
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

    res, err := s.Stocks.GetLastQuote(ctx, "AAPL")
    if err != nil {
        log.Fatal(err)
    }
    if res.StockLastQuoteResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                     | Type                                                                                          | Required                                                                                      | Description                                                                                   | Example                                                                                       |
| --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `ctx`                                                                                         | [context.Context](https://pkg.go.dev/context#Context)                                         | :heavy_check_mark:                                                                            | The context to use for the request.                                                           |                                                                                               |
| `ticker`                                                                                      | `string`                                                                                      | :heavy_check_mark:                                                                            | Stock ticker symbol, such as AAPL. Use the exact ticker for the company you want to research. | AAPL                                                                                          |
| `opts`                                                                                        | [][operations.Option](../../models/operations/option.md)                                      | :heavy_minus_sign:                                                                            | The options for this request.                                                                 |                                                                                               |

### Response

**[*operations.GetStockLastQuoteResponse](../../models/operations/getstocklastquoteresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetLastTrade

Get the most recent trade for a stock.

### Example Usage

<!-- UsageSnippet language="go" operationID="getStockLastTrade" method="get" path="/v1/stocks/last-trade" -->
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

    res, err := s.Stocks.GetLastTrade(ctx, "AAPL")
    if err != nil {
        log.Fatal(err)
    }
    if res.StockLastTradeResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                     | Type                                                                                          | Required                                                                                      | Description                                                                                   | Example                                                                                       |
| --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `ctx`                                                                                         | [context.Context](https://pkg.go.dev/context#Context)                                         | :heavy_check_mark:                                                                            | The context to use for the request.                                                           |                                                                                               |
| `ticker`                                                                                      | `string`                                                                                      | :heavy_check_mark:                                                                            | Stock ticker symbol, such as AAPL. Use the exact ticker for the company you want to research. | AAPL                                                                                          |
| `opts`                                                                                        | [][operations.Option](../../models/operations/option.md)                                      | :heavy_minus_sign:                                                                            | The options for this request.                                                                 |                                                                                               |

### Response

**[*operations.GetStockLastTradeResponse](../../models/operations/getstocklasttraderesponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetOpenClose

Get the open, close and afterhours prices of a stock on a specific date.

### Example Usage

<!-- UsageSnippet language="go" operationID="getStockOpenClose" method="get" path="/v1/stocks/open-close" -->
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

    res, err := s.Stocks.GetOpenClose(ctx, "AAPL", types.MustDateFromString("2024-01-15"), financedev.Pointer(true))
    if err != nil {
        log.Fatal(err)
    }
    if res.StockOpenCloseResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                             | Type                                                                                                                  | Required                                                                                                              | Description                                                                                                           | Example                                                                                                               |
| --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                 | [context.Context](https://pkg.go.dev/context#Context)                                                                 | :heavy_check_mark:                                                                                                    | The context to use for the request.                                                                                   |                                                                                                                       |
| `ticker`                                                                                                              | `string`                                                                                                              | :heavy_check_mark:                                                                                                    | Stock ticker symbol, such as AAPL. Use the exact ticker for the company you want to research.                         | AAPL                                                                                                                  |
| `date`                                                                                                                | [types.Date](../../types/date.md)                                                                                     | :heavy_check_mark:                                                                                                    | Date in YYYY-MM-DD format. Enter the specific calendar date you want to query.                                        | 2024-01-15                                                                                                            |
| `adjusted`                                                                                                            | `*bool`                                                                                                               | :heavy_minus_sign:                                                                                                    | Whether to adjust historical prices for stock splits. Use true for normalized charting and false for raw market data. | true                                                                                                                  |
| `opts`                                                                                                                | [][operations.Option](../../models/operations/option.md)                                                              | :heavy_minus_sign:                                                                                                    | The options for this request.                                                                                         |                                                                                                                       |

### Response

**[*operations.GetStockOpenCloseResponse](../../models/operations/getstockopencloseresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetPreviousDay

Get the previous day's OHLCV (Open, High, Low, Close, Volume) data for a stock.

### Example Usage

<!-- UsageSnippet language="go" operationID="getStockPreviousDay" method="get" path="/v1/stocks/prev" -->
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

    res, err := s.Stocks.GetPreviousDay(ctx, "AAPL", financedev.Pointer(true))
    if err != nil {
        log.Fatal(err)
    }
    if res.StockPreviousDayResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                             | Type                                                                                                                  | Required                                                                                                              | Description                                                                                                           | Example                                                                                                               |
| --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                 | [context.Context](https://pkg.go.dev/context#Context)                                                                 | :heavy_check_mark:                                                                                                    | The context to use for the request.                                                                                   |                                                                                                                       |
| `ticker`                                                                                                              | `string`                                                                                                              | :heavy_check_mark:                                                                                                    | Stock ticker symbol, such as AAPL. Use the exact ticker for the company you want to research.                         | AAPL                                                                                                                  |
| `adjusted`                                                                                                            | `*bool`                                                                                                               | :heavy_minus_sign:                                                                                                    | Whether to adjust historical prices for stock splits. Use true for normalized charting and false for raw market data. | true                                                                                                                  |
| `opts`                                                                                                                | [][operations.Option](../../models/operations/option.md)                                                              | :heavy_minus_sign:                                                                                                    | The options for this request.                                                                                         |                                                                                                                       |

### Response

**[*operations.GetStockPreviousDayResponse](../../models/operations/getstockpreviousdayresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetQuotes

Get NBBO (National Best Bid and Offer) quotes for a stock with historical quote data.

### Example Usage

<!-- UsageSnippet language="go" operationID="getStockQuotes" method="get" path="/v1/stocks/quotes" -->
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

    res, err := s.Stocks.GetQuotes(ctx, operations.GetStockQuotesRequest{
        Ticker: "AAPL",
        Timestamp: financedev.Pointer("2024-01-15"),
        TimestampFrom: financedev.Pointer("2024-01-01"),
        TimestampAfter: financedev.Pointer("2024-01-01"),
        TimestampTo: financedev.Pointer("2024-01-31"),
        TimestampBefore: financedev.Pointer("2024-01-31"),
        Order: operations.GetStockQuotesOrderAsc.ToPointer(),
        Limit: financedev.Pointer[int64](1000),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockQuotesResponse != nil {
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

| Parameter                                                                            | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `ctx`                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                | :heavy_check_mark:                                                                   | The context to use for the request.                                                  |
| `request`                                                                            | [operations.GetStockQuotesRequest](../../models/operations/getstockquotesrequest.md) | :heavy_check_mark:                                                                   | The request object to use for the request.                                           |
| `opts`                                                                               | [][operations.Option](../../models/operations/option.md)                             | :heavy_minus_sign:                                                                   | The options for this request.                                                        |

### Response

**[*operations.GetStockQuotesResponse](../../models/operations/getstockquotesresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetSnapshot

Get snapshot of all tickers or specific tickers with current day data including latest price, volume, and daily changes.

### Example Usage

<!-- UsageSnippet language="go" operationID="getStockSnapshots" method="get" path="/v1/stocks/snapshot" -->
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

    res, err := s.Stocks.GetSnapshot(ctx, financedev.Pointer("AAPL,TSLA,GOOG"), financedev.Pointer(false))
    if err != nil {
        log.Fatal(err)
    }
    if res.StockSnapshotsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                  | Type                                                                                                       | Required                                                                                                   | Description                                                                                                | Example                                                                                                    |
| ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                      | [context.Context](https://pkg.go.dev/context#Context)                                                      | :heavy_check_mark:                                                                                         | The context to use for the request.                                                                        |                                                                                                            |
| `tickers`                                                                                                  | `*string`                                                                                                  | :heavy_minus_sign:                                                                                         | Comma-separated list of tickers, such as AAPL,MSFT. Use this to request several companies in one call.     | AAPL,TSLA,GOOG                                                                                             |
| `includeOtc`                                                                                               | `*bool`                                                                                                    | :heavy_minus_sign:                                                                                         | Whether to include over-the-counter securities. Use true only when your product needs OTC market coverage. | false                                                                                                      |
| `opts`                                                                                                     | [][operations.Option](../../models/operations/option.md)                                                   | :heavy_minus_sign:                                                                                         | The options for this request.                                                                              |                                                                                                            |

### Response

**[*operations.GetStockSnapshotsResponse](../../models/operations/getstocksnapshotsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetTrades

Get tick-level trade data for a stock with precise timestamps.

### Example Usage

<!-- UsageSnippet language="go" operationID="getStockTrades" method="get" path="/v1/stocks/trades" -->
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

    res, err := s.Stocks.GetTrades(ctx, operations.GetStockTradesRequest{
        Ticker: "AAPL",
        Timestamp: financedev.Pointer("2024-01-15"),
        TimestampFrom: financedev.Pointer("2024-01-01"),
        TimestampAfter: financedev.Pointer("2024-01-01"),
        TimestampTo: financedev.Pointer("2024-01-31"),
        TimestampBefore: financedev.Pointer("2024-01-31"),
        Order: operations.GetStockTradesOrderAsc.ToPointer(),
        Limit: financedev.Pointer[int64](1000),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.StockTradesResponse != nil {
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

| Parameter                                                                            | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `ctx`                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                | :heavy_check_mark:                                                                   | The context to use for the request.                                                  |
| `request`                                                                            | [operations.GetStockTradesRequest](../../models/operations/getstocktradesrequest.md) | :heavy_check_mark:                                                                   | The request object to use for the request.                                           |
| `opts`                                                                               | [][operations.Option](../../models/operations/option.md)                             | :heavy_minus_sign:                                                                   | The options for this request.                                                        |

### Response

**[*operations.GetStockTradesResponse](../../models/operations/getstocktradesresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetUnifiedSnapshot

Get unified snapshots across asset classes (`stocks`, `options`, `fx`, `crypto`, `indices`). `ticker` accepts a single symbol only. Use `tickersAnyOf` for multiple symbols. If `ticker` contains multiple comma-separated values, the API returns 400: "Multiple tickers are not supported. Please provide a single ticker." If both `ticker` and `tickersAnyOf` are set, the API returns 400: "Cannot specify both ticker and tickersAnyOf. Use ticker for a single symbol or tickersAnyOf for multiple." For `type=options`, response items may include options-specific fields like `details`, `greeks`, `impliedVolatility`, `openInterest`, `breakEvenPrice`, and `underlyingAsset`; non-applicable fields are omitted.

### Example Usage

<!-- UsageSnippet language="go" operationID="getUnifiedSnapshot" method="get" path="/v1/stocks/unified-snapshot" -->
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

    res, err := s.Stocks.GetUnifiedSnapshot(ctx, operations.GetUnifiedSnapshotRequest{
        Type: operations.GetUnifiedSnapshotTypeStocks.ToPointer(),
        Ticker: financedev.Pointer("AAPL"),
        TickersAnyOf: financedev.Pointer("AAPL,TSLA,GOOG"),
        TickerFrom: financedev.Pointer("A"),
        TickerAfter: financedev.Pointer("A"),
        TickerTo: financedev.Pointer("Z"),
        TickerBefore: financedev.Pointer("Z"),
        Limit: financedev.Pointer[int64](10),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.UnifiedSnapshotResponse != nil {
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
| `request`                                                                                    | [operations.GetUnifiedSnapshotRequest](../../models/operations/getunifiedsnapshotrequest.md) | :heavy_check_mark:                                                                           | The request object to use for the request.                                                   |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.GetUnifiedSnapshotResponse](../../models/operations/getunifiedsnapshotresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |