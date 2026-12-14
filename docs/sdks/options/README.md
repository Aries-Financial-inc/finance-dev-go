# Options

## Overview

### Available Operations

* [GetActivity](#getactivity) - Get Options Activity
* [GetLastTrade](#getlasttrade) - Get Options Last Trade
* [GetOpenClose](#getopenclose) - Get Option Open/Close Data
* [GetPreviousDay](#getpreviousday) - Get Previous Day Option Data
* [GetQuotes](#getquotes) - Get Options Quotes
* [GetChainSnapshot](#getchainsnapshot) - Get option chain snapshot
* [GetContractSnapshot](#getcontractsnapshot) - Get option contract snapshot
* [GetTrades](#gettrades) - Get Options Trades
* [GetUnusualActivity](#getunusualactivity) - Get Options Unusual Activity by Symbol
* [ListContracts](#listcontracts) - Get Options Contract Symbols
* [ListExpiryDates](#listexpirydates) - Get Options Expiry Dates

## GetActivity

Retrieve unusual options activity including large block trades, high volume contracts, and significant changes in open interest.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOptionsActivity" method="get" path="/v1/options/activity" example="success" -->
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

    res, err := s.Options.GetActivity(ctx, operations.GetOptionsActivityRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionsActivityResponse != nil {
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
| `request`                                                                                    | [operations.GetOptionsActivityRequest](../../models/operations/getoptionsactivityrequest.md) | :heavy_check_mark:                                                                           | The request object to use for the request.                                                   |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.GetOptionsActivityResponse](../../models/operations/getoptionsactivityresponse.md), error**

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

Get the most recent trade for an options contract.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOptionLastTrade" method="get" path="/v1/options/last-trade" -->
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

    res, err := s.Options.GetLastTrade(ctx, "O:AAPL230120C00150000")
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionLastTradeResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                   | Type                                                                                                        | Required                                                                                                    | Description                                                                                                 | Example                                                                                                     |
| ----------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                       | [context.Context](https://pkg.go.dev/context#Context)                                                       | :heavy_check_mark:                                                                                          | The context to use for the request.                                                                         |                                                                                                             |
| `ticker`                                                                                                    | `string`                                                                                                    | :heavy_check_mark:                                                                                          | Options contract ticker symbol. Enter the exact option symbol returned by option search or chain endpoints. | O:AAPL230120C00150000                                                                                       |
| `opts`                                                                                                      | [][operations.Option](../../models/operations/option.md)                                                    | :heavy_minus_sign:                                                                                          | The options for this request.                                                                               |                                                                                                             |

### Response

**[*operations.GetOptionLastTradeResponse](../../models/operations/getoptionlasttraderesponse.md), error**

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

Retrieve option contract opening and closing prices with intraday trading ranges for specific option contracts.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOptionOpenClose" method="get" path="/v1/options/open-close" example="success" -->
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

    res, err := s.Options.GetOpenClose(ctx, "<value>", types.MustDateFromString("2024-10-03"))
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionOpenCloseResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                      | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `ctx`                                                                          | [context.Context](https://pkg.go.dev/context#Context)                          | :heavy_check_mark:                                                             | The context to use for the request.                                            |
| `ticker`                                                                       | `string`                                                                       | :heavy_check_mark:                                                             | OCC option ticker symbol (e.g., O:AAPL251219C00150000)                         |
| `date`                                                                         | [types.Date](../../types/date.md)                                              | :heavy_check_mark:                                                             | Date in YYYY-MM-DD format. Enter the specific calendar date you want to query. |
| `opts`                                                                         | [][operations.Option](../../models/operations/option.md)                       | :heavy_minus_sign:                                                             | The options for this request.                                                  |

### Response

**[*operations.GetOptionOpenCloseResponse](../../models/operations/getoptionopencloseresponse.md), error**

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

Retrieve the previous trading day's OHLC bar (open, high, low, close), volume, volume-weighted average price (VWAP), bar timestamp, and trade count for a single option contract. Useful for change-vs-yesterday comparisons, daily charts, and volatility/volume baselines.

### Example Usage: minimal

<!-- UsageSnippet language="go" operationID="getOptionPreviousDay" method="get" path="/v1/options/previous-day" example="minimal" -->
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

    res, err := s.Options.GetPreviousDay(ctx, "<value>")
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionPreviousDayResponse != nil {
        // handle response
    }
}
```
### Example Usage: success

<!-- UsageSnippet language="go" operationID="getOptionPreviousDay" method="get" path="/v1/options/previous-day" example="success" -->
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

    res, err := s.Options.GetPreviousDay(ctx, "<value>")
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionPreviousDayResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                           | Type                                                                                                                                                                                                                                                                | Required                                                                                                                                                                                                                                                            | Description                                                                                                                                                                                                                                                         |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                               | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                               | :heavy_check_mark:                                                                                                                                                                                                                                                  | The context to use for the request.                                                                                                                                                                                                                                 |
| `ticker`                                                                                                                                                                                                                                                            | `string`                                                                                                                                                                                                                                                            | :heavy_check_mark:                                                                                                                                                                                                                                                  | Option contract identifier in OCC/OSI format. The 21-character form is `ROOT + YYMMDD + C/P + strike-in-cents` (e.g. `AAPL251219C00150000` = AAPL Dec-19-2025 $150 Call). The optional `O:` prefix is accepted and stripped (so `O:AAPL251219C00150000` works too). |
| `opts`                                                                                                                                                                                                                                                              | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                            | :heavy_minus_sign:                                                                                                                                                                                                                                                  | The options for this request.                                                                                                                                                                                                                                       |

### Response

**[*operations.GetOptionPreviousDayResponse](../../models/operations/getoptionpreviousdayresponse.md), error**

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

Get quote data for options contracts including bid, ask, and Greeks.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOptionQuotes" method="get" path="/v1/options/quotes" -->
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

    res, err := s.Options.GetQuotes(ctx, operations.GetOptionQuotesRequest{
        Ticker: "O:AAPL230120C00150000",
        Timestamp: financedev.Pointer("2024-01-15"),
        TimestampFrom: financedev.Pointer("2024-01-01"),
        TimestampAfter: financedev.Pointer("2024-01-01"),
        TimestampTo: financedev.Pointer("2024-01-31"),
        TimestampBefore: financedev.Pointer("2024-01-31"),
        Order: operations.GetOptionQuotesOrderAsc.ToPointer(),
        Limit: financedev.Pointer[int64](1000),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionQuotesResponse != nil {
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

| Parameter                                                                              | Type                                                                                   | Required                                                                               | Description                                                                            |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `ctx`                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                  | :heavy_check_mark:                                                                     | The context to use for the request.                                                    |
| `request`                                                                              | [operations.GetOptionQuotesRequest](../../models/operations/getoptionquotesrequest.md) | :heavy_check_mark:                                                                     | The request object to use for the request.                                             |
| `opts`                                                                                 | [][operations.Option](../../models/operations/option.md)                               | :heavy_minus_sign:                                                                     | The options for this request.                                                          |

### Response

**[*operations.GetOptionQuotesResponse](../../models/operations/getoptionquotesresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetChainSnapshot

Returns a paginated snapshot of option contracts for an underlying equity. Supports optional filters on strike, expiration, and contract type. Query parameters use camelCase; pagination uses `nextUrl` in the response body. Uses the upstream chain snapshot data source.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOptionChainSnapshot" method="get" path="/v1/options/snapshot/chain/{underlyingAsset}" -->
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

    res, err := s.Options.GetChainSnapshot(ctx, operations.GetOptionChainSnapshotRequest{
        UnderlyingAsset: "AAPL",
        StrikePrice: financedev.Pointer("190"),
        ExpirationDate: types.MustNewDateFromString("2024-01-19"),
        ContractType: financedev.Pointer("call"),
        Limit: financedev.Pointer[int64](50),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionChainSnapshotResponse != nil {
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

| Parameter                                                                                            | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                | :heavy_check_mark:                                                                                   | The context to use for the request.                                                                  |
| `request`                                                                                            | [operations.GetOptionChainSnapshotRequest](../../models/operations/getoptionchainsnapshotrequest.md) | :heavy_check_mark:                                                                                   | The request object to use for the request.                                                           |
| `opts`                                                                                               | [][operations.Option](../../models/operations/option.md)                                             | :heavy_minus_sign:                                                                                   | The options for this request.                                                                        |

### Response

**[*operations.GetOptionChainSnapshotResponse](../../models/operations/getoptionchainsnapshotresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetContractSnapshot

Returns a point-in-time snapshot for a single option contract: details, day bar, last quote, last trade, Greeks, implied volatility, and underlying context when available. This endpoint does not paginate. Responses may be cached for approximately five minutes. Uses the upstream contract snapshot data source.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOptionContractSnapshot" method="get" path="/v1/options/snapshot/{underlyingAsset}/{optionContract}" -->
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

    res, err := s.Options.GetContractSnapshot(ctx, "AAPL", "O:AAPL260410C00110000")
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionContractSnapshotResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                   | Type                                                                        | Required                                                                    | Description                                                                 | Example                                                                     |
| --------------------------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------- |
| `ctx`                                                                       | [context.Context](https://pkg.go.dev/context#Context)                       | :heavy_check_mark:                                                          | The context to use for the request.                                         |                                                                             |
| `underlyingAsset`                                                           | `string`                                                                    | :heavy_check_mark:                                                          | Underlying equity symbol (for example AAPL).                                | AAPL                                                                        |
| `optionContract`                                                            | `string`                                                                    | :heavy_check_mark:                                                          | OCC-format options contract identifier (for example O:AAPL240119C00190000). | O:AAPL260410C00110000                                                       |
| `opts`                                                                      | [][operations.Option](../../models/operations/option.md)                    | :heavy_minus_sign:                                                          | The options for this request.                                               |                                                                             |

### Response

**[*operations.GetOptionContractSnapshotResponse](../../models/operations/getoptioncontractsnapshotresponse.md), error**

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

Get tick-level trade data for options contracts with precise timestamps.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOptionTrades" method="get" path="/v1/options/trades" -->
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

    res, err := s.Options.GetTrades(ctx, operations.GetOptionTradesRequest{
        Ticker: "O:AAPL230120C00150000",
        Timestamp: financedev.Pointer("2024-01-15"),
        TimestampFrom: financedev.Pointer("2024-01-01"),
        TimestampAfter: financedev.Pointer("2024-01-01"),
        TimestampTo: financedev.Pointer("2024-01-31"),
        TimestampBefore: financedev.Pointer("2024-01-31"),
        Order: operations.GetOptionTradesOrderAsc.ToPointer(),
        Limit: financedev.Pointer[int64](1000),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionTradesResponse != nil {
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

| Parameter                                                                              | Type                                                                                   | Required                                                                               | Description                                                                            |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `ctx`                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                  | :heavy_check_mark:                                                                     | The context to use for the request.                                                    |
| `request`                                                                              | [operations.GetOptionTradesRequest](../../models/operations/getoptiontradesrequest.md) | :heavy_check_mark:                                                                     | The request object to use for the request.                                             |
| `opts`                                                                                 | [][operations.Option](../../models/operations/option.md)                               | :heavy_minus_sign:                                                                     | The options for this request.                                                          |

### Response

**[*operations.GetOptionTradesResponse](../../models/operations/getoptiontradesresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetUnusualActivity

Retrieve options unusual activity for a specific underlying symbol (e.g. AAPL, TSLA). Returns options unusual activity data such as unusual volume and block trades. **Required scope:** options:information

### Example Usage

<!-- UsageSnippet language="go" operationID="getOptionsUnusualActivity" method="get" path="/v1/options/unusual_activity/{symbol}" -->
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

    res, err := s.Options.GetUnusualActivity(ctx, "<value>", operations.SourceDelayed.ToPointer())
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionsUnusualActivityResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `symbol`                                                 | `string`                                                 | :heavy_check_mark:                                       | Underlying stock symbol (e.g. AAPL, TSLA).               |
| `source`                                                 | [*operations.Source](../../models/operations/source.md)  | :heavy_minus_sign:                                       | Data source. Values are case-insensitive.                |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.GetOptionsUnusualActivityResponse](../../models/operations/getoptionsunusualactivityresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## ListContracts

Retrieve all option contract symbols (OCC symbols) for a specific underlying ticker and expiration date. Returns the complete list of available call and put contracts with their strike prices.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOptionContracts" method="get" path="/v1/options/{symbol}/contracts/{expiryDate}" example="success" -->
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

    res, err := s.Options.ListContracts(ctx, "<value>", types.MustDateFromString("2024-11-10"))
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionContractsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `symbol`                                                 | `string`                                                 | :heavy_check_mark:                                       | The underlying stock symbol (e.g., AAPL, TSLA, SPY)      |
| `expiryDate`                                             | [types.Date](../../types/date.md)                        | :heavy_check_mark:                                       | The expiration date in YYYY-MM-DD format                 |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.ListOptionContractsResponse](../../models/operations/listoptioncontractsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## ListExpiryDates

Retrieve all available expiration dates for options contracts of a specific underlying symbol. Returns a list of dates when options for the specified ticker expire.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOptionExpiryDates" method="get" path="/v1/options/{symbol}/expiry-dates" example="success" -->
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

    res, err := s.Options.ListExpiryDates(ctx, "<value>")
    if err != nil {
        log.Fatal(err)
    }
    if res.OptionExpiryDatesResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `symbol`                                                 | `string`                                                 | :heavy_check_mark:                                       | The underlying stock symbol (e.g., AAPL, TSLA, SPY)      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.ListOptionExpiryDatesResponse](../../models/operations/listoptionexpirydatesresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |