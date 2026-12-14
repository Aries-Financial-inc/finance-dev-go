# Market

## Overview

### Available Operations

* [GetEtbList](#getetblist) - Get Easy-to-Borrow List
* [SearchEtbSymbols](#searchetbsymbols) - Search Easy-to-Borrow Symbols
* [GetHolidays](#getholidays) - Get Market Holidays
* [GetStatus](#getstatus) - Get Market Status
* [GetEquityDetails](#getequitydetails) - Get equity details
* [GetOptionDetails](#getoptiondetails) - Get option details
* [Search](#search) - Search Symbols

## GetEtbList

Returns every symbol on today's easy-to-borrow (ETB) list: the complete set of US equities that can be sold short without first locating shares. A symbol on the list is easy to borrow and can be shorted normally; a symbol absent from it is hard to borrow (HTB) and cannot be shorted without a locate. Absence is a positive answer, not missing data. The list is replaced once per trading day before the market opens and does not change intraday. It is not account-scoped — borrowability is a property of the symbol, so every caller gets the same answer. The response can reach a few hundred KB because the borrowable universe runs to thousands of symbols; fetch it once per trading day and check membership locally, or use POST /v1/etb/search when you only care about a handful of symbols.

### Example Usage: not_loaded

<!-- UsageSnippet language="go" operationID="getEtbList" method="get" path="/v1/etb" example="not_loaded" -->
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

    res, err := s.Market.GetEtbList(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbListResponse != nil {
        // handle response
    }
}
```
### Example Usage: success

<!-- UsageSnippet language="go" operationID="getEtbList" method="get" path="/v1/etb" example="success" -->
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

    res, err := s.Market.GetEtbList(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbListResponse != nil {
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

**[*operations.GetEtbListResponse](../../models/operations/getetblistresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## SearchEtbSymbols

Answers borrowability for a batch of symbols. Use this instead of fetching the whole list when you only care about a handful — for example, deciding whether to show a short-sell option on a ticker page. This is a POST rather than a GET because a symbol list has no practical URL-length limit. Symbols are uppercased and trimmed before the lookup and duplicates collapse, so `count` can be lower than the number of symbols you sent; always read answers out of `results` by uppercase key rather than matching them against your request array by index. Reads the same underlying set as GET /v1/etb, so the two endpoints can never disagree.

### Example Usage: duplicatesCollapse

<!-- UsageSnippet language="go" operationID="searchEtbSymbols" method="post" path="/v1/etb/search" example="duplicatesCollapse" -->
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

    res, err := s.Market.SearchEtbSymbols(ctx, components.EtbSearchRequest{
        Symbols: []string{
            "aapl",
            " AAPL ",
            "AAPL",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbSearchResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat

<!-- UsageSnippet language="go" operationID="searchEtbSymbols" method="post" path="/v1/etb/search" example="flat" -->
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

    res, err := s.Market.SearchEtbSymbols(ctx, components.EtbSearchRequest{
        Symbols: []string{
            "AAPL",
            "GME",
            "msft",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbSearchResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_message

<!-- UsageSnippet language="go" operationID="searchEtbSymbols" method="post" path="/v1/etb/search" example="flat_message" -->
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

    res, err := s.Market.SearchEtbSymbols(ctx, components.EtbSearchRequest{
        Symbols: []string{
            "AAPL",
            "GME",
            "msft",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbSearchResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_string

<!-- UsageSnippet language="go" operationID="searchEtbSymbols" method="post" path="/v1/etb/search" example="flat_string" -->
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

    res, err := s.Market.SearchEtbSymbols(ctx, components.EtbSearchRequest{
        Symbols: []string{
            "AAPL",
            "GME",
            "msft",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbSearchResponse != nil {
        // handle response
    }
}
```
### Example Usage: flat_with_codes

<!-- UsageSnippet language="go" operationID="searchEtbSymbols" method="post" path="/v1/etb/search" example="flat_with_codes" -->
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

    res, err := s.Market.SearchEtbSymbols(ctx, components.EtbSearchRequest{
        Symbols: []string{
            "AAPL",
            "GME",
            "msft",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbSearchResponse != nil {
        // handle response
    }
}
```
### Example Usage: invalid_body

<!-- UsageSnippet language="go" operationID="searchEtbSymbols" method="post" path="/v1/etb/search" example="invalid_body" -->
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

    res, err := s.Market.SearchEtbSymbols(ctx, components.EtbSearchRequest{
        Symbols: []string{
            "AAPL",
            "GME",
            "msft",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbSearchResponse != nil {
        // handle response
    }
}
```
### Example Usage: missing_body

<!-- UsageSnippet language="go" operationID="searchEtbSymbols" method="post" path="/v1/etb/search" example="missing_body" -->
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

    res, err := s.Market.SearchEtbSymbols(ctx, components.EtbSearchRequest{
        Symbols: []string{
            "AAPL",
            "GME",
            "msft",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbSearchResponse != nil {
        // handle response
    }
}
```
### Example Usage: missing_symbols

<!-- UsageSnippet language="go" operationID="searchEtbSymbols" method="post" path="/v1/etb/search" example="missing_symbols" -->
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

    res, err := s.Market.SearchEtbSymbols(ctx, components.EtbSearchRequest{
        Symbols: []string{
            "AAPL",
            "GME",
            "msft",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbSearchResponse != nil {
        // handle response
    }
}
```
### Example Usage: mixedCase

<!-- UsageSnippet language="go" operationID="searchEtbSymbols" method="post" path="/v1/etb/search" example="mixedCase" -->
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

    res, err := s.Market.SearchEtbSymbols(ctx, components.EtbSearchRequest{
        Symbols: []string{
            "AAPL",
            "GME",
            "msft",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbSearchResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested

<!-- UsageSnippet language="go" operationID="searchEtbSymbols" method="post" path="/v1/etb/search" example="nested" -->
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

    res, err := s.Market.SearchEtbSymbols(ctx, components.EtbSearchRequest{
        Symbols: []string{
            "AAPL",
            "GME",
            "msft",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbSearchResponse != nil {
        // handle response
    }
}
```
### Example Usage: nested_error_object

<!-- UsageSnippet language="go" operationID="searchEtbSymbols" method="post" path="/v1/etb/search" example="nested_error_object" -->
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

    res, err := s.Market.SearchEtbSymbols(ctx, components.EtbSearchRequest{
        Symbols: []string{
            "AAPL",
            "GME",
            "msft",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbSearchResponse != nil {
        // handle response
    }
}
```
### Example Usage: too_many_symbols

<!-- UsageSnippet language="go" operationID="searchEtbSymbols" method="post" path="/v1/etb/search" example="too_many_symbols" -->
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

    res, err := s.Market.SearchEtbSymbols(ctx, components.EtbSearchRequest{
        Symbols: []string{
            "AAPL",
            "GME",
            "msft",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.EtbSearchResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                  | Type                                                                       | Required                                                                   | Description                                                                |
| -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `ctx`                                                                      | [context.Context](https://pkg.go.dev/context#Context)                      | :heavy_check_mark:                                                         | The context to use for the request.                                        |
| `request`                                                                  | [components.EtbSearchRequest](../../models/components/etbsearchrequest.md) | :heavy_check_mark:                                                         | The request object to use for the request.                                 |
| `opts`                                                                     | [][operations.Option](../../models/operations/option.md)                   | :heavy_minus_sign:                                                         | The options for this request.                                              |

### Response

**[*operations.SearchEtbSymbolsResponse](../../models/operations/searchetbsymbolsresponse.md), error**

### Errors

| Error Type                            | Status Code                           | Content Type                          |
| ------------------------------------- | ------------------------------------- | ------------------------------------- |
| apierrors.AuthenticationErrorEnvelope | 400                                   | application/json                      |
| apierrors.Unauthorized                | 401                                   | application/json                      |
| apierrors.Forbidden                   | 403                                   | application/json                      |
| apierrors.InternalServerError         | 500                                   | application/json                      |
| apierrors.APIError                    | 4XX, 5XX                              | \*/\*                                 |

## GetHolidays

Retrieve market holiday schedules showing dates when exchanges are closed for official holidays and early close days.

### Example Usage

<!-- UsageSnippet language="go" operationID="getMarketHolidays" method="get" path="/v1/market/holiday" example="default" -->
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

    res, err := s.Market.GetHolidays(ctx, components.ExchangeCodeUs)
    if err != nil {
        log.Fatal(err)
    }
    if res.MarketHolidayResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                      | Type                                                                                                                                           | Required                                                                                                                                       | Description                                                                                                                                    | Example                                                                                                                                        |
| ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                                                                          | :heavy_check_mark:                                                                                                                             | The context to use for the request.                                                                                                            |                                                                                                                                                |
| `exchange`                                                                                                                                     | [components.ExchangeCode](../../models/components/exchangecode.md)                                                                             | :heavy_check_mark:                                                                                                                             | exchange code (case-insensitive). Select from the Try it dropdown or use any value from the supported exchange list in the API reference page. | US                                                                                                                                             |
| `opts`                                                                                                                                         | [][operations.Option](../../models/operations/option.md)                                                                                       | :heavy_minus_sign:                                                                                                                             | The options for this request.                                                                                                                  |                                                                                                                                                |

### Response

**[*operations.GetMarketHolidaysResponse](../../models/operations/getmarketholidaysresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetStatus

Retrieve current market status indicating whether exchanges are open, closed, or in pre-market/after-hours trading sessions. Returns 400 when `exchange` is not a supported Finnhub exchange code; the error message lists the supported codes.

### Example Usage

<!-- UsageSnippet language="go" operationID="getMarketStatus" method="get" path="/v1/market/status" example="default" -->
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

    res, err := s.Market.GetStatus(ctx, components.ExchangeCodeUs)
    if err != nil {
        log.Fatal(err)
    }
    if res.MarketStatus != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                      | Type                                                                                                                                           | Required                                                                                                                                       | Description                                                                                                                                    | Example                                                                                                                                        |
| ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                                                                          | :heavy_check_mark:                                                                                                                             | The context to use for the request.                                                                                                            |                                                                                                                                                |
| `exchange`                                                                                                                                     | [components.ExchangeCode](../../models/components/exchangecode.md)                                                                             | :heavy_check_mark:                                                                                                                             | exchange code (case-insensitive). Select from the Try it dropdown or use any value from the supported exchange list in the API reference page. | US                                                                                                                                             |
| `opts`                                                                                                                                         | [][operations.Option](../../models/operations/option.md)                                                                                       | :heavy_minus_sign:                                                                                                                             | The options for this request.                                                                                                                  |                                                                                                                                                |

### Response

**[*operations.GetMarketStatusResponse](../../models/operations/getmarketstatusresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetEquityDetails

Batch equity details from an internal cache with an automatic fallback when cached quotes are unavailable. Response includes `data` with per-symbol fields (camelCase: `bidPrice`, `openPrice`, `totalVolume`, etc.); see `EquityDetailsDTO` and `GetEquityDetailsResponse`. At least one symbol is required.

### Example Usage

<!-- UsageSnippet language="go" operationID="getEquityDetails" method="get" path="/v1/marketdata/equities/details" -->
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

    res, err := s.Market.GetEquityDetails(ctx, "AAPL,MSFT")
    if err != nil {
        log.Fatal(err)
    }
    if res.GetEquityDetailsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                            | Type                                                                                                                                                 | Required                                                                                                                                             | Description                                                                                                                                          | Example                                                                                                                                              |
| ---------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                                                | :heavy_check_mark:                                                                                                                                   | The context to use for the request.                                                                                                                  |                                                                                                                                                      |
| `symbols`                                                                                                                                            | `string`                                                                                                                                             | :heavy_check_mark:                                                                                                                                   | One or more uppercase ticker symbols, separated by commas (e.g. `AAPL,MSFT,GOOGL`). Send at least one. The response order matches the request order. | AAPL,MSFT                                                                                                                                            |
| `opts`                                                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                                                             | :heavy_minus_sign:                                                                                                                                   | The options for this request.                                                                                                                        |                                                                                                                                                      |

### Response

**[*operations.GetEquityDetailsResponse](../../models/operations/getequitydetailsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## GetOptionDetails

Batch option contract details for one or more OSI option symbols. Response includes `data` with per-symbol pricing fields (`lastPrice`, `bidPrice`, `askPrice`, `midPrice`, `closePrice`) and an `errors` array for symbols that cannot be returned. At least one symbol is required.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOptionDetails" method="get" path="/v1/marketdata/options/details" -->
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

    res, err := s.Market.GetOptionDetails(ctx, "GOOG270115C00285000")
    if err != nil {
        log.Fatal(err)
    }
    if res.GetOptionDetailsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                          | Type                                                                                                                                               | Required                                                                                                                                           | Description                                                                                                                                        | Example                                                                                                                                            |
| -------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                                                                              | :heavy_check_mark:                                                                                                                                 | The context to use for the request.                                                                                                                |                                                                                                                                                    |
| `symbols`                                                                                                                                          | `string`                                                                                                                                           | :heavy_check_mark:                                                                                                                                 | One or more OSI option symbols, separated by commas (e.g. `GOOG270115C00285000`). Send at least one. The response order matches the request order. | GOOG270115C00285000                                                                                                                                |
| `opts`                                                                                                                                             | [][operations.Option](../../models/operations/option.md)                                                                                           | :heavy_minus_sign:                                                                                                                                 | The options for this request.                                                                                                                      |                                                                                                                                                    |

### Response

**[*operations.GetOptionDetailsResponse](../../models/operations/getoptiondetailsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |

## Search

Search for trading symbols including stocks, indices, options, and futures. **Prefixes:** '.' searches options (e.g. '.AAPL'); '/' searches futures (e.g. '/ES'). Without a prefix, searches stocks and indices together, merges matches, ranks them, and returns at most `limit` results. The '!' character is **not** a special prefix—only '.' and '/' are. Default limit is 20 if omitted (max 100).

### Example Usage: futures

<!-- UsageSnippet language="go" operationID="searchMarketSymbols" method="get" path="/v1/marketdata/search" example="futures" -->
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

    res, err := s.Market.Search(ctx, "/ES", financedev.Pointer[int64](20))
    if err != nil {
        log.Fatal(err)
    }
    if res.SearchSymbolResponse != nil {
        // handle response
    }
}
```
### Example Usage: option

<!-- UsageSnippet language="go" operationID="searchMarketSymbols" method="get" path="/v1/marketdata/search" example="option" -->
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

    res, err := s.Market.Search(ctx, ".AAPL", financedev.Pointer[int64](20))
    if err != nil {
        log.Fatal(err)
    }
    if res.SearchSymbolResponse != nil {
        // handle response
    }
}
```
### Example Usage: stock

<!-- UsageSnippet language="go" operationID="searchMarketSymbols" method="get" path="/v1/marketdata/search" example="stock" -->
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

    res, err := s.Market.Search(ctx, "AAPL", financedev.Pointer[int64](20))
    if err != nil {
        log.Fatal(err)
    }
    if res.SearchSymbolResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                     | Type                                                                                                                                                                                                          | Required                                                                                                                                                                                                      | Description                                                                                                                                                                                                   |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                         | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                                            | The context to use for the request.                                                                                                                                                                           |
| `query`                                                                                                                                                                                                       | `string`                                                                                                                                                                                                      | :heavy_check_mark:                                                                                                                                                                                            | Text the user entered in symbol search. Use `AAPL` for stocks and indices, `.AAPL` for option-chain style searches, and `/ES` for futures. Do not use `!` as a special prefix; it is treated as literal text. |
| `limit`                                                                                                                                                                                                       | `*int64`                                                                                                                                                                                                      | :heavy_minus_sign:                                                                                                                                                                                            | Maximum number of matches to return. Use a small number for autocomplete and a larger number for full search pages. Default is 20; minimum is 1; maximum is 100.                                              |
| `opts`                                                                                                                                                                                                        | [][operations.Option](../../models/operations/option.md)                                                                                                                                                      | :heavy_minus_sign:                                                                                                                                                                                            | The options for this request.                                                                                                                                                                                 |

### Response

**[*operations.SearchMarketSymbolsResponse](../../models/operations/searchmarketsymbolsresponse.md), error**

### Errors

| Error Type                    | Status Code                   | Content Type                  |
| ----------------------------- | ----------------------------- | ----------------------------- |
| apierrors.BadRequest          | 400                           | application/json              |
| apierrors.Unauthorized        | 401                           | application/json              |
| apierrors.Forbidden           | 403                           | application/json              |
| apierrors.NotFound            | 404                           | application/json              |
| apierrors.InternalServerError | 500                           | application/json              |
| apierrors.APIError            | 4XX, 5XX                      | \*/\*                         |